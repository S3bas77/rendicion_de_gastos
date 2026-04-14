package utils

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"context"
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	"log"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/redis/go-redis/v9"
)

type RedisManager struct {
	repo   ports.ParametrosPort // ← Aquí va tu interfaz ya existente
	redis  *redis.Client
	prefix string
}

func NewRedisManager(repo ports.ParametrosPort, redis *redis.Client, prefix string) *RedisManager {
	return &RedisManager{
		repo:   repo,
		redis:  redis,
		prefix: prefix,
	}
}

func (pm *RedisManager) LoadParamsToRedis(ctx context.Context) error {
	parametros, err := pm.repo.GetAll()
	if err != nil {
		return fmt.Errorf("error consultando parámetros: %w", err)
	}

	for _, param := range parametros {
		if param.Codigo == "" {
			log.Println("⚠️ Parámetro sin código, ignorado")
			continue
		}

		key := fmt.Sprintf("%s%s", pm.prefix, param.Codigo)
		value := param.Valor

		err := pm.redis.Set(ctx, key, value, 0).Err()
		if err != nil {
			log.Printf("❌ Error guardando en Redis [%s]: %v", key, err)
		}
	}

	return nil
}

func (pm *RedisManager) GetParam(ctx context.Context, codigo string) (*models.Parametros, error) {
	key := pm.prefixedKey(codigo)

	val, err := pm.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, fmt.Errorf("clave no encontrada en Redis: %s", codigo)
	} else if err != nil {
		return nil, err
	}

	var param models.Parametros
	if err := json.Unmarshal([]byte(val), &param); err != nil {
		return nil, fmt.Errorf("error deserializando parámetro: %w", err)
	}
	return &param, nil
}

func (pm *RedisManager) RefreshParam(ctx context.Context, codigo string) error {
	param, err := pm.repo.GetByCodigo(codigo)
	if err != nil {
		return fmt.Errorf("error consultando parámetro [%s]: %w", codigo, err)
	}

	data, _ := json.Marshal(param)
	return pm.redis.Set(ctx, pm.prefixedKey(codigo), data, 0).Err()
}

func (pm *RedisManager) prefixedKey(codigo string) string {
	if pm.prefix != "" {
		return pm.prefix + codigo
	}
	return codigo
}

func (pm *RedisManager) GetRawValue(ctx context.Context, codigo string) (string, error) {
	key := pm.prefixedKey(codigo)
	val, err := pm.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("clave no encontrada en Redis: %s", codigo)
	} else if err != nil {
		return "", err
	}
	return val, nil
}

func (pm *RedisManager) UpdateParamInRedis(ctx context.Context, codigo string, nuevoValor string) error {
	key := pm.prefixedKey(codigo)
	err := pm.redis.Set(ctx, key, nuevoValor, 0).Err()
	if err != nil {
		return fmt.Errorf("error actualizando parámetro en Redis [%s]: %w", key, err)
	}
	log.Printf("🔄 Parámetro actualizado en Redis: %s = %s", key, nuevoValor)
	return nil
}

func (pm *RedisManager) DeleteParamFromRedis(ctx context.Context, codigo string) error {
	key := pm.prefixedKey(codigo)
	err := pm.redis.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("error eliminando parámetro de Redis [%s]: %w", key, err)
	}
	log.Printf("🗑️ Parámetro eliminado de Redis: %s", key)
	return nil
}

func (pm *RedisManager) AddParamToRedis(ctx context.Context, param *models.Parametros) error {
	if param == nil || param.Codigo == "" {
		return fmt.Errorf("el parámetro es nulo o no tiene código")
	}

	key := pm.prefixedKey(param.Codigo)
	val := param.Valor

	err := pm.redis.Set(ctx, key, val, 0).Err()
	if err != nil {
		return fmt.Errorf("error guardando parámetro en Redis [%s]: %w", key, err)
	}

	return nil
}

// PublishCron publica un string al canal dado con validaciones y timeout.
// key = canal (ej. "cron:reload"), clave = payload (ej. "reload")
func (pm *RedisManager) PublishCron(ctx context.Context, key string, clave string) error {
	// defensivo: pm/redis no nulos
	if pm == nil || pm.redis == nil {
		return errors.New("redis manager no inicializado")
	}

	// validar canal y comando
	ch, err := sanitizeKey(key)
	if err != nil {
		return fmt.Errorf("publish invalid channel: %w", err)
	}
	cmd, err := sanitizeCmd(clave)
	if err != nil {
		return fmt.Errorf("publish invalid command: %w", err)
	}

	// timeout corto para no colgar el proceso
	cctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()

	// publicar (sin loguear contenido sensible)
	if err := pm.redis.Publish(cctx, ch, cmd).Err(); err != nil {
		// no exponer cmd en el error para no filtrar datos
		return fmt.Errorf("publish redis error (channel=%s): %w", ch, err)
	}

	return nil
}

// sanitizeKey valida canal: no vacío, longitud, charset y prefijo cron:
func sanitizeKey(key string) (string, error) {
	key = strings.TrimSpace(strings.ToLower(key))
	if key == "" {
		return "", errors.New("canal vacío")
	}
	if len(key) > maxChannelLen {
		return "", fmt.Errorf("canal demasiado largo (>%d)", maxChannelLen)
	}
	if !strings.HasPrefix(key, defaultCronPrefix) {
		return "", fmt.Errorf("canal debe empezar con %q", defaultCronPrefix)
	}
	if !chanSafeRe.MatchString(key) {
		return "", errors.New("canal contiene caracteres no permitidos")
	}
	// (Opcional) aplica allow-list estricta
	if len(allowedChannels) > 0 {
		if _, ok := allowedChannels[key]; !ok {
			return "", fmt.Errorf("canal no permitido: %q", key)
		}
	}
	return key, nil
}

// sanitizeCmd valida payload: utf-8, sin vacío, sin romper límites
func sanitizeCmd(cmd string) (string, error) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return "", errors.New("comando vacío")
	}
	if !utf8.ValidString(cmd) {
		return "", errors.New("comando no es UTF-8 válido")
	}
	if len(cmd) > maxPayloadLen {
		return "", fmt.Errorf("comando demasiado grande (>%d bytes)", maxPayloadLen)
	}
	// Opcional: bloquear saltos de línea/control chars si no los quieres
	if strings.ContainsAny(cmd, "\r\n\t") {
		return "", errors.New("comando contiene caracteres de control no permitidos")
	}
	return cmd, nil
}

// Reglas de seguridad/validación
const (
	defaultCronPrefix = "cron:" // obligamos a que los canales sean de cron
	maxChannelLen     = 128     // evita keys absurdamente largas
	maxPayloadLen     = 4096    // ~4KB: suficiente para comandos simples
	publishTimeout    = 2 * time.Second
)

var (
	// Sólo caracteres seguros para canal: letras, números, :, -, _, .
	chanSafeRe = regexp.MustCompile(`^[a-z0-9:\-_.]+$`)

	// (Opcional) allow-list si quieres restringir aún más los canales válidos
	// Deja vacío si no quieres forzar una lista:
	allowedChannels = map[string]struct{}{
		"cron:reload": {},
		// "cron:sync":  {},
	}
)
