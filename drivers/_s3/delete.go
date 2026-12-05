package _s3

import (
	"DeleterServer/domain"
	"context"
	"time"

	"log/slog"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Deleter struct {
	fileName string
	ctx      context.Context
	cancel   context.CancelFunc
	conn     *ConnectCredentials
}

func (s *Deleter) CloseSource() {
	s.cancel()
}
func NewS3Deleter(conn *ConnectCredentials) *Deleter {
	return &Deleter{
		conn: conn,
	}
}
func (s *Deleter) Deleter(fileName string) error {
	x := &s3.DeleteObjectInput{
		Bucket: aws.String(s.conn.bucket),
		Key:    aws.String(fileName),
	}
	_, err := s.conn.conn.DeleteObject(s.ctx, x)
	if err != nil {
		slog.Debug("S3Delete: error to delete an object", "ERROR", err)
		return err
	}
	return nil
}

func (s *Deleter) Make() (domain.Delete, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	s.ctx = ctx
	s.cancel = cancel
	return s, nil
}
