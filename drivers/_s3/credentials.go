package _s3

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const ErrorS3Credentials = "s3 requires access_key, secret_access_key, url and region"
const ErrorConnectS3 = "can't connect to a _s3 server"
const ErrorBucket = "a bucket wasn't created"

type ConnectCredentials struct {
	bucket string
	conn   *s3.Client
}

func ConnectS3() (*ConnectCredentials, error) {
	tr := &http.Transport{
		MaxIdleConns:        200,
		MaxIdleConnsPerHost: 300,
		MaxConnsPerHost:     300,
	}
	var accessKey, secretKey, endpoint, region string
	if accessKey, secretKey, endpoint, region = os.Getenv("access_key"), os.Getenv("secret_access_key"), os.Getenv("url"), os.Getenv("region"); accessKey == "" || secretKey == "" || endpoint == "" || region == "" {
		slog.Error(ErrorS3Credentials)
		return nil, errors.New(ErrorS3Credentials)
	}
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithHTTPClient(&http.Client{Transport: tr}),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
		config.WithRetryMaxAttempts(6),
		config.WithRetryMode("adaptive"),
		config.WithBaseEndpoint(endpoint),
		config.WithRegion(region))
	if err != nil {
		slog.Error("EstablishS3:error to establish connect", "ERROR", err)
		return nil, errors.New(ErrorConnectS3)
	}

	client := s3.NewFromConfig(cfg, func(options *s3.Options) {})
	var bucket string
	if bucket = os.Getenv("bucket"); bucket == "" {
		slog.Error("Generate3: a bucket is empty")
		return nil, errors.New(ErrorBucket)
	}
	return &ConnectCredentials{
		bucket: bucket,
		conn:   client,
	}, nil
}
