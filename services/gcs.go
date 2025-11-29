package services

import (
	"context"
	"encoding/json"
	"fmt"
	"go-lyra-management/config"
	"io"
	"io/ioutil"
	"net/url"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

var gcsClient *storage.Client

// var gcsBucket = "hisi-bucket" // Ganti dengan nama bucket kamu

var serviceAccountEmail string
var serviceAccountKey []byte

// init() -> inisialisasi client dan parsing credential
func InitGCSService() {
	initGCS()
}
func initGCS() {
	ctx := context.Background()

	// Path credential JSON (ubah sesuai lokasi file di server kamu)
	//credPath := "C:/Users/ahmsp/Documents/project/go-hin-management/config/hotel-int-sanur-indonesia-46b2d3e7151d.json"
	credPath := config.GCSPath

	// Init client
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(credPath))
	if err != nil {
		panic(fmt.Sprintf("❌ Failed to connect to GCS: %v", err))
	}
	gcsClient = client

	// Baca credential JSON untuk ambil email & private_key
	b, err := ioutil.ReadFile(credPath)
	if err != nil {
		panic(fmt.Sprintf("❌ Failed to read credential file: %v", err))
	}
	var cred struct {
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
	}
	if err := json.Unmarshal(b, &cred); err != nil {
		panic(fmt.Sprintf("❌ Failed to parse credential JSON: %v", err))
	}
	serviceAccountEmail = cred.ClientEmail
	serviceAccountKey = []byte(cred.PrivateKey)

	fmt.Println("✅ GCS client initialized for bucket:", config.GCSBucket)
}

// UploadToGCS uploads a file and returns its signed URL
// UploadToGCS uploads a file to GCS and returns the object path (not signed URL)
func UploadToGCS(file io.Reader, filename string, contentType string) (string, error) {
	ctx := context.Background()

	wc := gcsClient.Bucket(config.GCSBucket).Object(filename).NewWriter(ctx)
	wc.ContentType = contentType

	// Copy isi file ke GCS
	if _, err := io.Copy(wc, file); err != nil {
		return "", fmt.Errorf("failed to copy file to GCS: %w", err)
	}

	// Tutup writer supaya commit ke GCS
	if err := wc.Close(); err != nil {
		return "", fmt.Errorf("failed to close GCS writer: %w", err)
	}

	// Return path saja (misalnya: "staging/gallery/1234/abc.jpg")
	return filename, nil
}

// GetPresignedFileURL generates signed URL for existing object
func GetPresignedFileURL(bucketName, objectName string) (string, error) {
	url, err := storage.SignedURL(bucketName, objectName, &storage.SignedURLOptions{
		GoogleAccessID: serviceAccountEmail,
		PrivateKey:     serviceAccountKey,
		Method:         "GET",
		Expires:        time.Now().Add(15 * time.Minute),
	})
	if err != nil {
		return "", err
	}
	return url, nil
}

// DeleteFileFromGCS deletes object from GCS
func DeleteFileFromGCS(bucketName, objectName string) error {
	ctx := context.Background()
	return gcsClient.Bucket(bucketName).Object(objectName).Delete(ctx)
}

// ExtractBucketAndObject parses bucket and object from URL
func ExtractBucketAndObject(fileURL string) (string, string, error) {
	fmt.Println("🔍 Full URL:", fileURL)

	u, err := url.Parse(fileURL)
	if err != nil {
		fmt.Println("❌ URL parse error:", err)
		return "", "", err
	}

	path := strings.TrimPrefix(u.Path, "/")
	fmt.Println("🔍 Parsed Path:", u.Path)
	fmt.Println("🔍 Trimmed Path:", path)

	parts := strings.SplitN(path, "/", 2)
	fmt.Println("🔍 Parts:", parts)

	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid path: %s", path)
	}

	bucket := parts[0]
	object := parts[1]

	fmt.Println("✅ Bucket:", bucket)
	fmt.Println("✅ Object:", object)

	return bucket, object, nil
}
