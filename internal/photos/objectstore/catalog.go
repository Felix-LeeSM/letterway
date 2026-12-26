package objectstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"

	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

type Static = photos.Static

var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

func Prepare(person, id string, raw []byte, avatar bool) (Static, photos.Images, error) {
	img, err := photos.Normalize(raw)
	if err != nil || !safeID.MatchString(person) || !safeID.MatchString(id) || max(img.Width, img.Height) > 800 || avatar && (img.Width != 400 || img.Height != 400) {
		return Static{}, photos.Images{}, errStorage
	}
	base := fmt.Sprintf("personas/%s/%s/", person, id)
	return Static{
		Full:   base + fmt.Sprintf("%x.jpg", sha256.Sum256(img.Full)),
		Thumb:  base + fmt.Sprintf("%x.jpg", sha256.Sum256(img.Thumbnail)),
		Width:  img.Width,
		Height: img.Height,
	}, img, nil
}

func (b Bucket) SyncPhoto(ctx context.Context, person, id string, raw []byte, avatar bool) (Static, error) {
	a, img, err := Prepare(person, id, raw, avatar)
	if err != nil {
		return Static{}, err
	}
	for key, data := range map[string][]byte{a.Full: img.Full, a.Thumb: img.Thumbnail} {
		_, err = b.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: &key})
		if err == nil {
			continue
		}
		var api smithy.APIError
		if !errors.As(err, &api) || (api.ErrorCode() != "NotFound" && api.ErrorCode() != "NoSuchKey") {
			return Static{}, errStorage
		}
		_, err = b.client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(bucket), Key: &key, Body: bytes.NewReader(data), IfNoneMatch: aws.String("*"), ContentType: aws.String("image/jpeg")})
		if err != nil {
			return Static{}, errStorage
		}
	}
	return a, nil
}
