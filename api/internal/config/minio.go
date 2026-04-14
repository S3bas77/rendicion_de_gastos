package config

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func normalizeEndpoint(ep string) string {
	ep = strings.TrimSpace(ep)
	ep = strings.TrimPrefix(ep, "http://")
	ep = strings.TrimPrefix(ep, "https://")
	return ep
}

func GetMinioClient(conf *Config) (*minio.Client, error) {
	endpoint := normalizeEndpoint(conf.MinioEndpoint)

	region := strings.TrimSpace(conf.MinioRegion)
	if region == "" {
		region = "us-east-1" // debe coincidir con MINIO_REGION_NAME
	}

	// 🔐 MinIO en :9000 ahora es HTTPS → usamos Secure=true
	// 👇 En dev, relajamos la verificación porque la CA de mkcert no está instalada en el contenedor
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // DEV ONLY
	}

	cli, err := minio.New(endpoint, &minio.Options{
		Creds:        credentials.NewStaticV4(conf.MinioAccessKey, conf.MinioSecretKey, ""),
		Secure:       true,                   // HTTPS interno
		Region:       region,                 // evita ?location=
		BucketLookup: minio.BucketLookupPath, // estilo path (host:puerto/bucket/obj)
		Transport:    tr,
	})
	if err != nil {
		return nil, fmt.Errorf("crear cliente MinIO: %w", err)
	}

	// Verificación del bucket con mejor diagnóstico
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	ok, err := cli.BucketExists(ctx, conf.MinioBucket)
	if err != nil {
		er := minio.ToErrorResponse(err)
		return nil, fmt.Errorf("verificar bucket %q: %s (code=%s, resource=%s)", conf.MinioBucket, er.Message, er.Code, er.Resource)
	}
	if !ok {
		return nil, fmt.Errorf("bucket %q no existe (crear vía init.sh)", conf.MinioBucket)
	}

	return cli, nil
}
