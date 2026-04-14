package usecase

import (
	"GoTest/internal/logger"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"

	"golang.org/x/crypto/bcrypt"
)

// modelUsuario = alias para acortar referencias
type modelUsuario = models.Usuario

type UsuarioService struct {
	api             ports.UsuarioPort
	tokenPort       ports.TokenServicePort
	grupos          ports.UsuarioGrupoPort
	redis           ports.RedisConfigProvider
	oidcUserInfoURL string
}

// NewUsuarioService crea el servicio de Usuario inyectando el puerto
func NewUsuarioService(api ports.UsuarioPort, tp ports.TokenServicePort, grupos ports.UsuarioGrupoPort, cfg ports.RedisConfigProvider, userInfoURL string) *UsuarioService {
	if strings.TrimSpace(userInfoURL) == "" {
		userInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
	}
	return &UsuarioService{api: api, tokenPort: tp, grupos: grupos, redis: cfg, oidcUserInfoURL: userInfoURL}
}

// GetByID retorna el usuario por su ID
func (s *UsuarioService) GetByID(id uint) (*modelUsuario, error) {
	return s.api.GetByID(id)
}

func (s *UsuarioService) GetByEmail(email string) (*models.Usuario, error) {
	em := strings.TrimSpace(strings.ToLower(email))
	if em == "" {
		return nil, fmt.Errorf("email vacío")
	}

	// OJO: aquí usamos el repo, no s.api
	u, err := s.api.GetByEmail(em)
	if err != nil {
		return nil, err
	}
	if u == nil {
		// aquí forzamos el 404 arriba en el handler
		return nil, fmt.Errorf("no existe un usuario con el correo %s", em)
	}

	return u, nil
}

func (s *UsuarioService) GetDTOByEmail(email string) (*dto.UsuarioDTO, error) {
	usuario, err := s.api.GetDTOByEmail(email)
	if err != nil {
		return nil, err
	}

	return &dto.UsuarioDTO{
		ID:             uint(usuario.ID),
		Username:       usuario.Username,
		NombreCompleto: usuario.NombreCompleto,
		Correo:         usuario.Correo,
		Tipo:           usuario.Tipo,
	}, nil
}

// GetAll retorna todos los usuarios
func (s *UsuarioService) GetAll() ([]*modelUsuario, error) {
	return s.api.GetAll()
}

// Update modifica un usuario (sin tocar contraseña)
func (s *UsuarioService) Update(obj *modelUsuario) error {
	if obj == nil {
		return fmt.Errorf("usuario vacío")
	}
	return s.api.Update(obj)
}

func (s *UsuarioService) Delete(id uint) error {
	return s.api.Delete(id)
}

var (
	ErrUsernameTaken = errors.New("el username ya está registrado")
	ErrEmailTaken    = errors.New("el correo ya está registrado")
)

func (s *UsuarioService) Create(obj *modelUsuario) (string, error) {
	if obj == nil {
		return "", fmt.Errorf("usuario vacío")
	}

	// Normalizar username/email (case-insensitive)
	obj.Username = strings.TrimSpace(strings.ToLower(obj.Username))
	obj.Correo = strings.TrimSpace(strings.ToLower(obj.Correo))

	// 1) Verificar duplicado por username
	if obj.Username != "" {
		if u, _ := s.api.GetByUserName(obj.Username); u != nil {
			return "", ErrUsernameTaken
		}
	}

	// 2) Verificar duplicado por email
	if obj.Correo != "" {
		if u, _ := s.api.GetByEmail(obj.Correo); u != nil {
			return "", ErrEmailTaken
		}
	}

	// 3) Generar contraseña si no vino (cliente no envía pass)
	plain := strings.TrimSpace(obj.Pass)
	if plain == "" {
		var err error
		plain, err = SecurePassword(12) // usa la versión segura que ya hicimos
		if err != nil {
			return "", fmt.Errorf("no se pudo generar contraseña: %w", err)
		}
	}

	// 4) Hashear
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("error al encriptar contraseña: %w", err)
	}
	obj.Pass = string(hashed)

	// 5) Persistir
	if err := s.api.Create(obj); err != nil {
		// Fallback por si la BD también tiene unique constraints y explotó la carrera
		// (útil si tienes índices únicos en username/correo)
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") ||
			strings.Contains(strings.ToLower(err.Error()), "unique") {
			// No sabemos cuál chocó, pero devolvemos un mensaje genérico
			return "", fmt.Errorf("username o correo ya registrados")
		}
		return "", err
	}

	return plain, nil
}

func (s *UsuarioService) GetUsuario(ctx context.Context, filters []filter.FieldSearch) (*models.Usuario, error) {
	// Obtener los usuarios aplicando filtros y limitando a un solo registro (paginación con PageSize = 1)
	usuariosPtr, _, err := s.api.ListAll(ctx, filters, filter.Pagination{Page: 1, PageSize: 1, SortBy: "date_created", SortDesc: true})
	if err != nil {
		return nil, fmt.Errorf("error al obtener usuarios: %w", err)
	}

	// Verificar si se encontró un usuario
	if len(usuariosPtr) == 0 {
		return nil, fmt.Errorf("no se encontró el usuario con los filtros proporcionados")
	}

	// Retornar el primer usuario encontrado
	return usuariosPtr[0], nil
}

func (s *UsuarioService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) (dto.PagedResponse[models.Usuario], error) {
	usuariosPtr, cantidad, err := s.api.ListAll(ctx, filters, pagination)
	if err != nil {
		return dto.PagedResponse[models.Usuario]{}, fmt.Errorf("error al obtener usuarios: %w", err)
	}

	// Convertir []*models.ExpenseRequest -> []models.ExpenseRequest
	usuarios := make([]models.Usuario, len(usuariosPtr))
	for i, ptr := range usuariosPtr {
		if ptr != nil {
			usuarios[i] = *ptr
		}
	}

	return dto.PagedResponse[models.Usuario]{
		Data:         usuarios,
		TotalRecords: cantidad,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}

// Authenticate recibe un username y password en texto plano, y valida si coinciden.
// - Busca al usuario por username.
// - Compara el hash almacenado con la contraseña recibida.
// - Si coincide, retorna el usuario completo (podrías omitir el hash antes de devolverlo).
// En usecase/usuario_service.go
// Cambiamos la firma para que devuelva (*models.Usuario, string, error)
func (s *UsuarioService) Authenticate(username, password string) (*dto.AuthResponse, error) {
	if username == "" || password == "" {
		return nil, fmt.Errorf("usuario o contraseña vacíos")
	}

	usuario, err := s.api.GetByUserName(username)
	if err != nil || usuario == nil {
		return nil, fmt.Errorf("credenciales inválidas")
	}

	hash := strings.TrimSpace(usuario.Pass)
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return nil, fmt.Errorf("credenciales inválidas")
	}

	accessToken, err := s.tokenPort.GenerateToken(usuario)
	if err != nil {
		return nil, fmt.Errorf("error generando access token: %w", err)
	}

	refreshToken, err := s.tokenPort.GenerateRefreshToken(usuario)
	if err != nil {
		return nil, fmt.Errorf("error generando refresh token: %w", err)
	}

	usuario.Pass = ""

	/*grupposAsignados, err := s.grupos.GetByUserID(uint(usuario.ID), false)

	if err != nil {
		logger.Log.Error("No se pudieron cargar los grupos", err)
	} else {
		usuario.UsuarioGrupo = grupposAsignados
	}*/
	if len(usuario.UsuarioGrupo) == 0 {
		if grupposAsignados, err := s.grupos.GetByUserID(uint(usuario.ID), true); err == nil {
			usuario.UsuarioGrupo = grupposAsignados
		} else {
			logger.Log.Error("No se pudieron cargar los grupos", err)
		}
	}

	// ⏳ Obtener expiraciones dinámicas desde configuración
	accessExpMin, err := s.redis.GetInt64(utils.JWTExpirationMinutes)
	if err != nil {
		return nil, fmt.Errorf("error al obtener jwt_expiration_minutes: %w", err)
	}

	refreshExpMin, err := s.redis.GetInt64(utils.JWTRefreshExpirationMinutes)
	if err != nil {
		return nil, fmt.Errorf("error al obtener jwt_refresh_expiration_minutes: %w", err)
	}

	return BuildAuthResponse(usuario, accessToken, refreshToken, time.Duration(accessExpMin)*time.Minute, time.Duration(refreshExpMin)*time.Minute), nil
}

// usecase/usuario_service.go
func (s *UsuarioService) RefreshToken(refreshToken string) (*dto.AuthResponse, error) {
	// 1. Validar el token y extraer datos mínimos del usuario (ej. ID)
	claims, err := s.tokenPort.ValidateToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("refresh token inválido: %w", err)
	}

	// 2. Obtener el usuario completo desde la BD usando el ID
	usuario, err := s.api.GetByID(uint(claims.ID))
	if err != nil {
		return nil, fmt.Errorf("usuario no encontrado: %w", err)
	}

	// 3. Regenerar tokens
	newAccessToken, err := s.tokenPort.GenerateToken(usuario)
	if err != nil {
		return nil, fmt.Errorf("error generando nuevo access token: %w", err)
	}
	newRefreshToken, err := s.tokenPort.GenerateRefreshToken(usuario)
	if err != nil {
		return nil, fmt.Errorf("error generando nuevo refresh token: %w", err)
	}

	// 4. Obtener expiraciones desde Redis
	accessExpMin, err := s.redis.GetInt64(utils.JWTExpirationMinutes)
	if err != nil {
		return nil, fmt.Errorf("error al obtener jwt_expiration_minutes: %w", err)
	}
	refreshExpMin, err := s.redis.GetInt64(utils.JWTRefreshExpirationMinutes)
	if err != nil {
		return nil, fmt.Errorf("error al obtener jwt_refresh_expiration_minutes: %w", err)
	}

	usuario.Pass = ""

	// 5. Retornar la respuesta autenticada
	return BuildAuthResponse(usuario, newAccessToken, newRefreshToken,
		time.Duration(accessExpMin)*time.Minute,
		time.Duration(refreshExpMin)*time.Minute), nil
}

func BuildAuthResponse(user *models.Usuario, accessToken, refreshToken string, accessExp, refreshExp time.Duration) *dto.AuthResponse {
	return &dto.AuthResponse{
		AccessToken:      accessToken,
		RefreshToken:     refreshToken,
		TokenType:        "Bearer",
		ExpiresIn:        int64(accessExp.Seconds()),
		RefreshExpiresIn: int64(refreshExp.Seconds()),
		Usuario:          user,
	}
}

var (
	ErrCurrentPasswordInvalid = errors.New("la contraseña actual no es válida")
	ErrNewPasswordSame        = errors.New("la nueva contraseña no puede ser igual a la actual")
)

func (s *UsuarioService) ChangePassword(ctx context.Context, userID uint, current, newPwd string) error {
	if userID == 0 {
		return errors.New("usuario inválido")
	}

	current = strings.TrimSpace(current)
	newPwd = strings.TrimSpace(newPwd)
	if current == "" {
		return errors.New("la contraseña actual es obligatoria")
	}
	if newPwd == "" {
		return errors.New("la nueva contraseña es obligatoria")
	}

	// 1) Obtener usuario
	usr, err := s.api.GetByID(userID)
	if err != nil || usr == nil {
		return fmt.Errorf("usuario no encontrado: %w", err)
	}

	// 2) Validar contraseña actual
	storedHash := strings.TrimSpace(usr.Pass)
	if storedHash == "" {
		return errors.New("no hay contraseña previa registrada")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(current)); err != nil {
		return ErrCurrentPasswordInvalid
	}

	// 3) Evitar nueva igual a actual (comparando en claro)
	if current == newPwd {
		return ErrNewPasswordSame
	}

	// 4) Hashear nueva
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPwd), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("error al encriptar la nueva contraseña: %w", err)
	}
	usr.Pass = string(hashed)

	// 5) Bajar flag y marcar fecha (si existen en tu modelo)
	// Asegúrate de tener estos campos en models.Usuario:
	//   MustChangePassword    bool
	//   LastPasswordChangedAt *time.Time
	if u, ok := any(usr).(*models.Usuario); ok {
		u.MustChangePassword = false
	}

	// 6) Persistir
	if err := s.api.UpdatePassword(usr); err != nil {
		return fmt.Errorf("error actualizando contraseña: %w", err)
	}
	return nil
}

func (s *UsuarioService) ValidateAccessToken(token string) (*models.Usuario, error) {
	return s.tokenPort.ValidateToken(token)
}

func (s *UsuarioService) GetByUsername(username string) (*models.Usuario, error) {
	un := strings.TrimSpace(strings.ToLower(username))
	if un == "" {
		return nil, fmt.Errorf("username vacío")
	}
	// Normalizar comportamiento: si repo devuelve ErrRecordNotFound, regresa (nil, nil)
	u, err := s.api.GetByUserName(un)
	if err != nil {
		// Si tu repo no convierte ErrRecordNotFound a (nil, nil), puedes hacerlo aquí:
		if strings.Contains(strings.ToLower(err.Error()), "record not found") {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

// Buscar usuario por sap code
func (s *UsuarioService) FindBySapCode(code string) (*models.Usuario, error) {
	clean := strings.TrimSpace(code)
	if clean == "" {
		return nil, fmt.Errorf("sap code vacío")
	}
	return s.api.GetBySapCode(clean)
}

// Verificar existencia (excluyendo un ID opcional)
func (s *UsuarioService) ExistsBySapCode(code string, excludeID uint) (bool, error) {
	clean := strings.TrimSpace(code)
	if clean == "" {
		return false, nil
	}
	return s.api.ExistsBySapCode(clean, excludeID)
}

func (s *UsuarioService) GetUsuariosPorGrupo(grupoID int, businessUnitID int) ([]*models.Usuario, error) {
	users, err := s.api.GetUsuariosPorGrupo(grupoID, businessUnitID)
	if err != nil {
		return nil, fmt.Errorf("Usuarios no encontrados")
	}
	return users, nil
}

func (s *UsuarioService) ExistsByUserCodeSap(code string, excludeID uint) (bool, error) {
	clean := strings.TrimSpace(code)
	if clean == "" {
		return false, nil
	}
	return s.api.ExistsByUserCodeSap(clean, excludeID)
}
