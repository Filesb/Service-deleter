package _s3

import (
	"DeleterServer/domain"
	"context"
	"time"

	//"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"log/slog"
)

type Deleter struct {
	fileName string
	ctx      context.Context
	cancel   context.CancelFunc
	conn     *s3.Client
}

func NewS3Deleter() *Deleter {
	return &Deleter{}
}

func (s *Deleter) Deleter(fileName string) error {
	x := &s3.DeleteObjectInput{
		Bucket: aws.String(s3Cred.getBucket()),
		Key:    aws.String(s.GetFileName()),
	}

	_, err := s.conn.DeleteObject(s.ctx, s.control)
	if err != nil {
		slog.Debug("S3Delete: error to delete an object", "ERROR", err)
		return ErrorFileDeleted
	}
	return nil
}

func (s *Deleter) Make() (domain.Delete, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	s.ctx = ctx
	s.cancel = cancel
	s.conn = s3Cred.getConnect()
	return s, nil
}
