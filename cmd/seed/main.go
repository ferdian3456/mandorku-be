package main

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/minio/minio-go/v7"
	"go.uber.org/zap"
)

// Loads demo data: runs seeds/demo_seed.sql, then uploads every file in seeds/images
// to the S3 bucket using its path relative to seeds/images as the object key.
// Run from the repository root: go run ./cmd/seed
func main() {
	koanf := shared.NewKoanf()
	log := shared.NewZap(koanf)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pg := shared.NewPostgresqlPool(ctx, koanf, log)
	defer pg.Close()
	s3 := shared.NewS3Client(ctx, koanf, log)
	bucket := koanf.String("S3_BUCKET_NAME")

	sql, err := os.ReadFile("seeds/demo_seed.sql")
	if err != nil {
		log.Fatal("Failed to read seed file", zap.Error(err))
	}
	if _, err = pg.Exec(ctx, string(sql)); err != nil {
		log.Fatal("Failed to run seed sql", zap.Error(err))
	}
	log.Info("Seed sql applied")

	root := "seeds/images"
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		key, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		key = filepath.ToSlash(key)
		_, err = s3.FPutObject(ctx, bucket, key, path, minio.PutObjectOptions{ContentType: "image/jpeg"})
		if err != nil {
			return err
		}
		log.Info("Uploaded seed image", zap.String("key", key))
		return nil
	})
	if err != nil {
		log.Fatal("Failed to upload seed images", zap.Error(err))
	}

	log.Info("Seed completed")
}
