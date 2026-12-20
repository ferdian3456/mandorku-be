package shared

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func NewFiber() *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:           "",
		BodyLimit:         105 * 1024 * 1024,
		ReadBufferSize:    4096,
		WriteBufferSize:   4096,
		Concurrency:       256 * 1024,
		IdleTimeout:       30 * time.Second,
		ReadTimeout:       120 * time.Second,
		WriteTimeout:      60 * time.Second,
		DisableKeepalive:  false,
		ReduceMemoryUsage: true,
		JSONEncoder:       sonic.Marshal,
		JSONDecoder:       sonic.Unmarshal,
		ErrorHandler:      NewErrorHandler(),
	})

	return app
}

func NewKoanf() *koanf.Koanf {
	k := koanf.New(".")
	err := k.Load(file.Provider(".env"), dotenv.Parser())
	if err != nil {
		log.Fatalf("Failed to load .env files: %v", err)
	}

	return k
}

func NewPostgresqlPool(ctx context.Context, config *koanf.Koanf, log *zap.Logger) *pgxpool.Pool {
	dsn := config.String("POSTGRES_URL")
	pgxConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal("Failed to parse postgresql config", zap.Error(err))
	}

	pgxConfig.MaxConns = 20
	pgxConfig.MinConns = 5
	pgxConfig.MaxConnLifetime = 30 * time.Minute
	pgxConfig.MaxConnIdleTime = 5 * time.Minute
	pgxConfig.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, pgxConfig)
	if err != nil {
		log.Fatal("Failed to create pgx pool", zap.Error(err))
	}

	err = pool.Ping(ctx)
	if err != nil {
		log.Fatal("Failed to ping postgresql", zap.Error(err))
	}

	log.Info("Postgresql connection pool initialized",
		zap.String("host", pgxConfig.ConnConfig.Host),
		zap.Uint16("port", pgxConfig.ConnConfig.Port),
		zap.String("database", pgxConfig.ConnConfig.Database),
		zap.Int32("max_conns", pgxConfig.MaxConns),
		zap.Int32("min_conns", pgxConfig.MinConns),
		zap.Duration("max_conn_lifetime", pgxConfig.MaxConnLifetime),
		zap.Duration("max_conn_idletime", pgxConfig.MaxConnIdleTime),
		zap.Duration("health_check_period", pgxConfig.HealthCheckPeriod),
	)

	return pool
}

func NewRedisClient(ctx context.Context, config *koanf.Koanf, log *zap.Logger) *redis.Client {
	redisUrl := config.String("REDIS_URL")
	redisPassword := config.String("REDIS_PASSWORD")
	rdb := redis.NewClient(&redis.Options{
		Addr:            redisUrl,
		Password:        redisPassword,
		DB:              0,
		MinIdleConns:    10,
		PoolSize:        100,
		PoolTimeout:     30 * time.Second,
		DialTimeout:     5 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		MaxRetries:      3,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,
	})

	err := rdb.Ping(ctx).Err()
	if err != nil {
		log.Fatal("Failed to ping redis", zap.Error(err))
	}

	log.Info("Redis client initialized",
		zap.String("addr", redisUrl),
		zap.Int("min_idle_conns", rdb.Options().MinIdleConns),
		zap.Int("pool_size", rdb.Options().PoolSize),
		zap.Duration("pool_timeout", rdb.Options().PoolTimeout),
		zap.Duration("dial_timeout", rdb.Options().DialTimeout),
		zap.Duration("read_timeout", rdb.Options().ReadTimeout),
		zap.Duration("write_timeout", rdb.Options().WriteTimeout),
		zap.Int("max_retries", rdb.Options().MaxRetries),
		zap.Duration("min_retry_backoff", rdb.Options().MinRetryBackoff),
		zap.Duration("max_retry_backoff", rdb.Options().MaxRetryBackoff),
	)

	return rdb
}

func NewS3Client(ctx context.Context, config *koanf.Koanf, log *zap.Logger) *minio.Client {
	s3Endpoint := config.String("S3_ENDPOINT")
	rustfsAccessKey := config.String("RUSTFS_ACCESS_KEY")
	rustfsSecretKey := config.String("RUSTFS_SECRET_KEY")
	s3UseSSL := config.Bool("S3_USE_SSL")
	s3Region := config.String("S3_REGION")
	s3BucketName := config.String("S3_BUCKET_NAME")

	mc, err := minio.New(s3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(rustfsAccessKey, rustfsSecretKey, ""),
		Secure: s3UseSSL,
		Region: s3Region,
	})
	if err != nil {
		log.Fatal("Failed to create s3 client", zap.Error(err))
	}

	err = mc.MakeBucket(ctx, s3BucketName, minio.MakeBucketOptions{Region: s3Region})
	if err != nil {
		// Check to see if we already own this bucket (which happens if you run this twice)
		exists, errBucketExists := mc.BucketExists(ctx, s3BucketName)
		if errBucketExists == nil && exists {
			log.Info("S3 bucket already exists", zap.String("bucket", s3BucketName))
		} else {
			log.Fatal("Failed to create S3 bucket", zap.Error(err), zap.String("bucket", s3BucketName))
		}
	} else {
		log.Info("Successfully created S3 bucket", zap.String("bucket", s3BucketName))
	}

	log.Info("S3 client initialized",
		zap.String("s3_endpoint", s3Endpoint),
		zap.String("bucket", s3BucketName),
		zap.String("s3_region", s3Region),
		zap.Bool("s3_use_ssl", s3UseSSL),
	)

	return mc
}

// NewS3PresignClient builds a client that is only used to sign object URLs for clients (mobile app).
// It uses S3_PUBLIC_ENDPOINT, the storage address the phone can reach, and falls back to S3_ENDPOINT.
// No request is sent while signing because the region is set.
func NewS3PresignClient(config *koanf.Koanf, log *zap.Logger) *minio.Client {
	endpoint := config.String("S3_PUBLIC_ENDPOINT")
	if endpoint == "" {
		endpoint = config.String("S3_ENDPOINT")
	}

	mc, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(config.String("RUSTFS_ACCESS_KEY"), config.String("RUSTFS_SECRET_KEY"), ""),
		Secure: config.Bool("S3_USE_SSL"),
		Region: config.String("S3_REGION"),
	})
	if err != nil {
		log.Fatal("Failed to create s3 presign client", zap.Error(err))
	}

	return mc
}

func NewZap(config *koanf.Koanf) *zap.Logger {
	logLevel := config.String("LOG_LEVEL")
	level, err := zapcore.ParseLevel(logLevel)
	if err != nil {
		level = zapcore.InfoLevel
	}

	encCfg := zap.NewProductionEncoderConfig()
	encCfg.TimeKey = "timestamp"
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encCfg.EncodeDuration = func(d time.Duration, e zapcore.PrimitiveArrayEncoder) {
		e.AppendFloat64(float64(d.Microseconds()) / 1000)
	}

	core := zapcore.NewCore(zapcore.NewJSONEncoder(encCfg), zapcore.AddSync(os.Stdout), level)
	z := zap.New(core, zap.AddCaller())

	z.Info("Zap logger initialiezd", zap.String("log_level", logLevel))

	return z
}
