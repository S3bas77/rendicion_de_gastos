package miniofx

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type S3Config struct {
	Bucket         string
	PublicEndpoint string // ej: "https://localhost:9000" (recomendado)
	AccessKey      string
	SecretKey      string
	Region         string // default: "us-east-1" (debe coincidir con MINIO_REGION_NAME)
	ForcePathStyle bool   // default: true (URL: https://host:puerto/bucket/obj)
	// Deprecated (se ignora para evitar confusiones):
	UseSSL bool `json:"-"` // NO USAR; el esquema se toma de PublicEndpoint
}

type S3 struct {
	Cli    *minio.Client // cliente interno (minio:9000) - lo construyes afuera
	Signer *minio.Client // firma con host público (https://localhost:9000)
	Bucket string
}

func NewS3WithClient(internal *minio.Client, cfg S3Config) (*S3, error) {
	if internal == nil {
		return nil, fmt.Errorf("cliente interno nil")
	}
	if strings.TrimSpace(cfg.Bucket) == "" {
		return nil, fmt.Errorf("bucket requerido")
	}
	if strings.TrimSpace(cfg.PublicEndpoint) == "" {
		return nil, fmt.Errorf("PublicEndpoint requerido (ej: https://localhost:9000)")
	}

	pubURL, err := url.Parse(cfg.PublicEndpoint)
	if err != nil || pubURL.Scheme == "" || pubURL.Host == "" {
		return nil, fmt.Errorf("PublicEndpoint inválido (usa https://host:puerto): %w", err)
	}

	secure := strings.EqualFold(pubURL.Scheme, "https")

	region := strings.TrimSpace(cfg.Region)
	if region == "" {
		region = "us-east-1"
	}

	lookup := minio.BucketLookupPath // path-style por defecto
	if !cfg.ForcePathStyle {
		lookup = minio.BucketLookupAuto
	}

	// El signer NO hace red; solo necesita host, credenciales, región y estilo.
	signer, err := minio.New(pubURL.Host, &minio.Options{
		Creds:        credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure:       secure,
		Region:       region, // evita GET ?location=
		BucketLookup: lookup, // path-style para que el cert de "localhost" sea válido
	})
	if err != nil {
		return nil, fmt.Errorf("crear signer: %w", err)
	}

	return &S3{Cli: internal, Signer: signer, Bucket: cfg.Bucket}, nil
}
