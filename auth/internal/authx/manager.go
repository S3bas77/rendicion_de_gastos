package authx

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	jwtv4 "github.com/golang-jwt/jwt/v4"
	"golang.org/x/sync/singleflight"
)

const skew = 60 * time.Second

type Manager struct {
	repo *Repo
	mem  *SessionStore
	sf   singleflight.Group
}

func NewManager(repo *Repo, store *SessionStore) *Manager {
	return &Manager{repo: repo, mem: store}
}

func metaURL(meta JSONB) string {
	if meta == nil {
		return ""
	}
	for _, k := range []string{"url", "endpoint", "end_point", "base_url", "service_layer_url"} {
		if v, ok := meta[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	return ""
}

// Resuelve URL con prioridad: Meta → src.URL (sin consultar business_units)
func (m *Manager) resolveURL(src *AuthSource, meta JSONB) string {
	if u := metaURL(meta); u != "" {
		return u
	}
	if src != nil && strings.TrimSpace(src.URL) != "" {
		return strings.TrimSpace(src.URL)
	}
	return ""
}

// --- GetHeaders ---

func (m *Manager) GetHeaders(ctx context.Context, req *HeadersRequest) (*HeadersResponse, error) {
	// ---------- Fast-path por nombre (cache en memoria/redis) ----------
	if strings.TrimSpace(req.Name) != "" {
		if sv, _, err := m.mem.GetByName(ctx, req.Name); err == nil && sv != nil && !isExpiringSoon(sv) {

			token := getStr(sv.Token)
			cookieVal := getStr(sv.Cookie)

			// En fast-path normalmente no cargamos la fuente aún
			var src *AuthSource

			// Forzar login si no hay credenciales en cache
			if token == "" && cookieVal == "" {
				if s, err := m.repo.GetSourceByName(req.Name); err == nil && s != nil {
					v, err, _ := m.sf.Do(fmt.Sprintf("src:%d", s.ID), func() (any, error) {
						return m.getOrLogin(ctx, s, req.HeadersOverride, req.BodyOverride, req.Name)
					})
					if err == nil {
						sv = v.(*SessionValue)
						token = getStr(sv.Token)
						cookieVal = getStr(sv.Cookie)
					}
					src = s
				}
			}

			// Template de headers
			tpl := req.HeadersTemplate
			if len(tpl) == 0 {
				tpl = defaultTemplateFor(token, cookieVal, looksSAPLike(sv.Meta))
				if req.CookieName != "" && (cookieVal != "" || token != "") {
					v := cookieVal
					if v == "" {
						v = token
					}
					tpl["Cookie"] = req.CookieName + "=${cookie}"
					cookieVal = v
				}
			}

			// Construir salida de headers (out)
			out := applyTemplate(tpl, token, cookieVal, req.CookieName)
			for k, v := range req.StaticHeaders {
				out[k] = v
			}

			expStr := "(sin exp)"
			if sv.ExpiresAt != nil {
				expStr = sv.ExpiresAt.Local().Format(time.RFC3339)
			}

			// URL: primero Meta; si no hay, cargar fuente por nombre y tomar src.URL
			urlVal := metaURL(sv.Meta)
			if urlVal == "" {
				if src == nil { // aún no cargamos la fuente
					if s, err := m.repo.GetSourceByName(req.Name); err == nil && s != nil {
						src = s
					}
				}
				urlVal = m.resolveURL(src, sv.Meta)

				// cachear en Meta + Redis para futuros fast-path
				if urlVal != "" {
					if sv.Meta == nil {
						sv.Meta = JSONB{}
					}
					sv.Meta["url"] = urlVal
					if src != nil && src.ID > 0 {
						_ = m.mem.Save(ctx, src.ID, sv)
					}
					_ = m.mem.SaveByName(ctx, req.Name, sv)
				}
			}

			return &HeadersResponse{
				SourceID:   0,
				SourceName: req.Name,
				ExpiresAt:  expStr,
				Headers:    out,
				URL:        urlVal,
			}, nil
		}
	}

	// ---------- Resolver fuente desde BD (ruta normal) ----------
	var (
		src *AuthSource
		err error
	)
	if req.ID != nil && *req.ID > 0 {
		src, err = m.repo.GetSourceByID(*req.ID)
	} else if strings.TrimSpace(req.Name) != "" {
		src, err = m.repo.GetSourceByName(req.Name)
	} else {
		return nil, fmt.Errorf("proveer id o name")
	}
	if err != nil {
		return nil, err
	}

	// singleflight + login/cache por ID
	v, err, _ := m.sf.Do(fmt.Sprintf("src:%d", src.ID), func() (any, error) {
		return m.getOrLogin(ctx, src, req.HeadersOverride, req.BodyOverride, req.Name)
	})
	if err != nil {
		return nil, err
	}
	sv := v.(*SessionValue)

	token := getStr(sv.Token)
	cookieVal := getStr(sv.Cookie)

	tpl := req.HeadersTemplate
	if len(tpl) == 0 {
		tpl = defaultTemplateFor(token, cookieVal, looksSAPLike(sv.Meta))
		if req.CookieName != "" && (cookieVal != "" || token != "") {
			v := cookieVal
			if v == "" {
				v = token
			}
			tpl["Cookie"] = req.CookieName + "=${cookie}"
			cookieVal = v
		}
	}

	out := applyTemplate(tpl, token, cookieVal, req.CookieName)
	for k, v := range req.StaticHeaders {
		out[k] = v
	}

	expStr := "(sin exp)"
	if sv.ExpiresAt != nil {
		expStr = sv.ExpiresAt.Local().Format(time.RFC3339)
	}

	// URL solo: Meta → src.URL
	urlVal := m.resolveURL(src, sv.Meta)

	return &HeadersResponse{
		SourceID:   src.ID,
		SourceName: src.Name,
		ExpiresAt:  expStr,
		Headers:    out,
		URL:        urlVal,
	}, nil
}

func (m *Manager) getOrLogin(ctx context.Context, src *AuthSource, hdrOv, bodyOv JSONB, srcName string) (*SessionValue, error) {
	// 1) Redis por ID
	if sv, _, err := m.mem.Get(ctx, src.ID); err == nil && sv != nil {
		if !isExpiringSoon(sv) {
			return sv, nil
		}
	}
	// 2) lock distribuido por ID
	ok, err := m.mem.TryLock(ctx, src.ID, 30*time.Second)
	if err != nil {
		return nil, err
	}
	if ok {
		defer m.mem.Unlock(ctx, src.ID)
		// doble-check
		if sv, _, err := m.mem.Get(ctx, src.ID); err == nil && sv != nil && !isExpiringSoon(sv) {
			return sv, nil
		}
		// login
		sv, raw, status, lerr := m.doLogin(ctx, src, hdrOv, bodyOv)
		m.repo.Log(src.ID, status, raw, errToStr(lerr))
		if lerr != nil {
			return nil, lerr
		}

		if sv.Meta == nil {
			sv.Meta = JSONB{}
		}
		if v, ok := sv.Meta["url"].(string); !ok || strings.TrimSpace(v) == "" {
			if u := m.resolveURL(src, sv.Meta); u != "" {
				sv.Meta["url"] = u
			}
		}
		if srcName == "" {
			srcName = src.Name
		}
		sv.Meta["source_name"] = srcName

		// guardar en Redis por ID y NOMBRE
		if err := m.mem.Save(ctx, src.ID, sv); err != nil {
			return nil, err
		}
		if strings.TrimSpace(srcName) != "" {
			_ = m.mem.SaveByName(ctx, srcName, sv)
		}
		return sv, nil
	}

	// 3) otro proceso logueando → esperar y leer
	select {
	case <-time.After(1200 * time.Millisecond):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if sv, _, err := m.mem.Get(ctx, src.ID); err == nil && sv != nil {
		return sv, nil
	}
	return nil, fmt.Errorf("no se pudo obtener sesión (lock en curso y sin valor en redis)")
}

// =============== LOGIN GENÉRICO (usa descifrados) ===============
func (m *Manager) doLogin(ctx context.Context, src *AuthSource, hdrOv, bodyOv JSONB) (*SessionValue, *string, *int, error) {
	base := strings.TrimRight(src.URL, "/")
	path := src.Path
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u := base + path

	method := strings.ToUpper(strings.TrimSpace(src.Method))
	if method == "" {
		method = http.MethodPost
	}

	// Headers finales
	finalHdr := map[string]any{}
	for k, v := range src.Headers {
		finalHdr[k] = v
	}
	for k, v := range hdrOv {
		finalHdr[k] = v
	}
	if !hasHeader(finalHdr, "Content-Type") {
		ct := "application/json"
		if src.DefaultContentType != nil && *src.DefaultContentType != "" {
			ct = *src.DefaultContentType
		}
		finalHdr["Content-Type"] = ct
	}
	if !hasHeader(finalHdr, "Accept") {
		finalHdr["Accept"] = "application/json"
	}
	if !hasHeader(finalHdr, "User-Agent") {
		finalHdr["User-Agent"] = "Mozilla/5.0 (compatible; authsvc/1.0)"
	}

	// Body final
	finalBody := map[string]any{}
	for k, v := range src.Body {
		finalBody[k] = v
	}
	for k, v := range bodyOv {
		finalBody[k] = v
	}

	// Serializar body JSON
	var bodyBuf *bytes.Reader
	if len(finalBody) > 0 {
		b, err := json.Marshal(finalBody)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("marshal login body: %w", err)
		}
		bodyBuf = bytes.NewReader(b)
	} else {
		if strings.Contains(strings.ToLower(src.Path), "/login") && strings.Contains(strings.ToLower(src.URL), "50000") {
			return nil, nil, nil, errors.New("login body vacío para SAP; faltan CompanyDB/UserName/Password")
		}
		bodyBuf = bytes.NewReader([]byte("{}"))
	}

	client := httpClient(src.TLSInsecure)
	req, err := http.NewRequestWithContext(ctx, method, u, bodyBuf)
	if err != nil {
		return nil, nil, nil, err
	}

	// Host override si viene en headers
	if hv, ok := headerString(finalHdr, "Host"); ok && hv != "" {
		req.Host = hv
		delete(finalHdr, "Host")
	}
	for k, v := range finalHdr {
		req.Header.Set(k, toString(v))
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	rawStr := string(raw)
	status := resp.StatusCode
	if status < 200 || status > 299 {
		return nil, &rawStr, &status, fmt.Errorf("status %d: %s", status, truncate(rawStr, 800))
	}

	// Parsear JSON
	var js any
	_ = json.Unmarshal(raw, &js)

	var token *string
	var cookie *string
	var exp *time.Time
	meta := JSONB{}

	// cookie_name
	if src.CookieName != nil && *src.CookieName != "" {
		for _, c := range resp.Cookies() {
			if c.Name == *src.CookieName {
				v := c.Value
				cookie = &v
				break
			}
		}
	}

	// token_field robusto: ruta exacta + fallback case-insensitive en raíz
	if tf := src.TokenField; token == nil && tf != nil && *tf != "" {
		if v := findJSONPath(js, *tf); v != nil {
			if s, ok := toStringOK(v); ok && s != "" {
				token = &s
			}
		}
		if token == nil {
			if m, ok := js.(map[string]any); ok {
				if s, ok := findKeyCI(m, *tf); ok && s != "" {
					token = &s
				}
			}
		}
	}

	// Heurísticas comunes si aún no hay token
	if token == nil {
		for _, k := range []string{"token", "access_token", "SessionId", "sessionid", "session_id"} {
			if v := findJSONPath(js, k); v != nil {
				if s, ok := toStringOK(v); ok && s != "" {
					token = &s
					break
				}
			}
		}
	}

	// Expiración por SessionTimeout (min)
	if v := findJSONPath(js, "SessionTimeout"); v != nil {
		if n, ok := toInt(v); ok {
			t := time.Now().Add(time.Duration(n)*time.Minute - skew)
			exp = &t
			meta["SessionTimeout"] = n
		}
	}
	// Expiración por config
	if exp == nil && src.ExpiresInSeconds != nil && *src.ExpiresInSeconds > 0 {
		t := time.Now().Add(time.Duration(*src.ExpiresInSeconds)*time.Second - skew)
		exp = &t
	}
	// Exp por JWT
	if exp == nil && token != nil {
		if t := parseJWTExp(*token); t != nil {
			exp = t
		}
	}
	// Fallback
	if exp == nil {
		t := time.Now().Add(m.mem.DefaultTTL - skew)
		exp = &t
	}

	return &SessionValue{Token: token, Cookie: cookie, ExpiresAt: exp, Meta: meta}, &rawStr, &status, nil
}

// ===== util =====
func httpClient(insecure bool) *http.Client {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: insecure}} //nolint:gosec
	return &http.Client{Timeout: 25 * time.Second, Transport: tr}
}

func findJSONPath(root any, path string) any {
	if root == nil || path == "" {
		return nil
	}
	cur := root
	for _, p := range strings.Split(path, ".") {
		switch n := cur.(type) {
		case map[string]any:
			cur = n[p]
		case []any:
			i, err := strconv.Atoi(p)
			if err != nil || i < 0 || i >= len(n) {
				return nil
			}
			cur = n[i]
		default:
			return nil
		}
	}
	return cur
}

func toInt(v any) (int, bool) {
	switch t := v.(type) {
	case float64:
		return int(t), true
	case json.Number:
		i, _ := strconv.Atoi(string(t))
		return i, true
	case int:
		return t, true
	}
	return 0, false
}

func parseJWTExp(tok string) *time.Time {
	t, _, err := (&jwtv4.Parser{}).ParseUnverified(tok, jwtv4.MapClaims{})
	if err != nil {
		return nil
	}
	if cl, ok := t.Claims.(jwtv4.MapClaims); ok {
		if v, ok := cl["exp"]; ok {
			switch x := v.(type) {
			case float64:
				tt := time.Unix(int64(x), 0).Add(-skew)
				return &tt
			case json.Number:
				i, _ := x.Int64()
				tt := time.Unix(i, 0).Add(-skew)
				return &tt
			}
		}
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func isExpiringSoon(sv *SessionValue) bool {
	return sv.ExpiresAt != nil && time.Now().Add(skew).After(*sv.ExpiresAt)
}

func expandTemplate(s string, vars map[string]string) string {
	out := s
	for k, v := range vars {
		out = strings.ReplaceAll(out, "${"+k+"}", v)
	}
	return out
}

func looksSAPLike(meta map[string]any) bool {
	if meta == nil {
		return false
	}
	_, ok := meta["SessionTimeout"]
	return ok
}

func errToStr(err error) *string {
	if err == nil {
		return nil
	}
	s := err.Error()
	return &s
}

// Construye headers base según token/cookie y si parece SAP
func defaultTemplateFor(token, _ string, looksSAP bool) map[string]string {
	h := map[string]string{}
	if looksSAP {
		if token != "" {
			//h["B1S-Session"] = "${token}"
			h["Cookie"] = "B1SESSION=${token}"
		}
	} else {
		if token != "" {
			h["Authorization"] = "Bearer ${token}"
		}
	}
	return h
}

// ------- helpers locales -------
func getStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func hasHeader(h map[string]any, key string) bool {
	for k := range h {
		if strings.EqualFold(k, key) {
			return true
		}
	}
	return false
}

func headerString(m map[string]any, key string) (string, bool) {
	for k, v := range m {
		if strings.EqualFold(k, key) {
			return toString(v), true
		}
	}
	return "", false
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case json.Number: // <-- poner antes que fmt.Stringer
		return t.String()
	case int:
		return strconv.Itoa(t)
	case int32:
		return strconv.FormatInt(int64(t), 10)
	case int64:
		return strconv.FormatInt(t, 10)
	case uint:
		return strconv.FormatUint(uint64(t), 10)
	case uint32:
		return strconv.FormatUint(uint64(t), 10)
	case uint64:
		return strconv.FormatUint(t, 10)
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case fmt.Stringer:
		return t.String()
	default:
		b, _ := json.Marshal(t) // fallback razonable
		return string(b)
	}
}

// Devuelve (string,bool) si se pudo convertir razonablemente a string (para token)
func toStringOK(v any) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case json.Number:
		return t.String(), true
	case fmt.Stringer:
		return t.String(), true
	}
	return "", false
}

// Busca una clave en el primer nivel del objeto, ignorando mayúsculas/minúsculas
func findKeyCI(m map[string]any, key string) (string, bool) {
	lk := strings.ToLower(key)
	for k, v := range m {
		if strings.ToLower(k) == lk {
			if s, ok := toStringOK(v); ok && s != "" {
				return s, true
			}
			break
		}
	}
	return "", false
}

func applyTemplate(tpl map[string]string, token, cookie, cookieName string) map[string]string {
	out := map[string]string{}
	vars := map[string]string{"token": token, "cookie": cookie, "cookieName": cookieName}
	for k, v := range tpl {
		out[k] = expandTemplate(v, vars)
	}
	return out
}

func (m *Manager) DoLoginPublic(ctx context.Context, src *AuthSource, hdrOv, bodyOv JSONB) (*SessionValue, *string, *int, error) {
	return m.doLogin(ctx, src, hdrOv, bodyOv)
}
