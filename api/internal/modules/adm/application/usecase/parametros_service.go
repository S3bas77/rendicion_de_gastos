package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils"
	"context"
	"fmt"
	"strings"
	"time"
)

// Alias para simplificar la referencia al modelo
type modelParametros = models.Parametros

type ParametrosService struct {
	api          ports.ParametrosPort
	redisManager *utils.RedisManager
}

// NewParametroService inicializa el servicio con el repositorio adecuado
func NewParametrosService(api ports.ParametrosPort, pm *utils.RedisManager) *ParametrosService {
	return &ParametrosService{
		api:          api,
		redisManager: pm,
	}
}

// GetByID obtiene un parámetro por ID
func (s *ParametrosService) GetByID(id uint) (*modelParametros, error) {
	return s.api.GetByID(id)
}

// Create crea un nuevo parámetro
func (s *ParametrosService) Create(obj *modelParametros) error {
	//return s.api.Create(obj)

	if err := s.api.Create(obj); err != nil {
		return err
	}

	return s.redisManager.AddParamToRedis(context.Background(), obj)
}

// GetAll obtiene todos los parámetros disponibles
func (s *ParametrosService) GetAll() ([]*modelParametros, error) {
	return s.api.GetAll()
}

// Recomendación: que tu servicio exponga Update con ctx
func (s *ParametrosService) Update(ctx context.Context, obj *modelParametros) error {
	if obj == nil {
		return fmt.Errorf("parametro nil")
	}

	// 1) Persistir en BD (fail-fast)
	if err := s.api.Update(obj); err != nil {
		return fmt.Errorf("db update param(id=%d, key=%q): %w", obj.ID, obj.SettingKey, err)
	}

	// 2) Refrescar cache en Redis (con timeout corto)
	{
		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := s.redisManager.AddParamToRedis(cctx, obj); err != nil {
			// Si Redis falla, devolvemos error (consistencia cache -> mejor fallar y reintentar)
			return fmt.Errorf("redis cache add (key=%q): %w", obj.SettingKey, err)
		}
	}

	// 3) Publicar solo si hay key+value y es un canal válido para cron
	if shouldPublish(obj.SettingKey, obj.SettingValue) {
		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if err := s.redisManager.PublishCron(cctx, obj.SettingKey, obj.SettingValue); err != nil {
			// Decide política: devolver error o solo loggear.
			// Aquí devolvemos error para que el caller decida reintentar.
			return fmt.Errorf("redis publish (channel=%q): %w", obj.SettingKey, err)
		}
	}

	return nil
}

// Regla mínima para publicar: canal válido + payload no vacío
func shouldPublish(key, val string) bool {
	key = strings.TrimSpace(strings.ToLower(key))
	val = strings.TrimSpace(val)
	if key == "" || val == "" {
		return false
	}
	// Publica solo eventos de cron (evita canales arbitrarios).
	return strings.HasPrefix(key, "cron:")
}

// Delete elimina un parámetro por ID
func (s *ParametrosService) Delete(id uint) error {
	//	return s.api.Delete(id)

	param, err := s.api.GetByID(id)
	if err != nil {
		return err
	}

	if err := s.api.Delete(id); err != nil {
		return err
	}

	return s.redisManager.DeleteParamFromRedis(context.Background(), param.Codigo)
}

// GetByCodigo obtiene un parámetro por su código único
func (s *ParametrosService) GetByCodigo(codigo string) (*modelParametros, error) {
	return s.api.GetByCodigo(codigo)
}

// FindByGrupo obtiene los parámetros filtrando por grupo
func (s *ParametrosService) FindByGrupo(grupo string) ([]*modelParametros, error) {
	return s.api.FindByGrupo(grupo)
}
