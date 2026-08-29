package service

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tigerowo/infinite-canvas/model"
)

func TestValidateEnabledStorageProviderTypes(t *testing.T) {
	if err := validateEnabledStorageProviderTypes([]model.StorageProvider{
		{Type: model.StorageProviderTypeS3, Enabled: true},
		{Type: model.StorageProviderTypeS3, Enabled: true},
	}); err != nil {
		t.Fatalf("same provider type should be allowed: %v", err)
	}
	if err := validateEnabledStorageProviderTypes([]model.StorageProvider{
		{Type: model.StorageProviderTypeWebDAV, Enabled: true},
		{Type: model.StorageProviderTypeWebDAV, Enabled: true},
	}); err != nil {
		t.Fatalf("same WebDAV type should be allowed: %v", err)
	}
	if err := validateEnabledStorageProviderTypes([]model.StorageProvider{
		{Type: model.StorageProviderTypeS3, Enabled: true},
		{Type: model.StorageProviderTypeWebDAV, Enabled: true},
	}); err == nil {
		t.Fatal("mixed enabled provider types should be rejected")
	}
	if err := validateEnabledStorageProviderTypes([]model.StorageProvider{{Type: "unknown"}}); err == nil {
		t.Fatal("unknown provider type should be rejected")
	}
}

func TestValidateUserStorageProviderTypes(t *testing.T) {
	enabled := true
	disabled := false
	if err := validateUserStorageProviderTypes(UserStorageProviders{
		S3:     &StorageObjectProviderInput{Enabled: &enabled},
		WebDAV: &StorageObjectProviderInput{Enabled: &disabled},
	}); err != nil {
		t.Fatalf("only one enabled user provider should be allowed: %v", err)
	}
	if err := validateUserStorageProviderTypes(UserStorageProviders{
		S3:     &StorageObjectProviderInput{Enabled: &enabled},
		WebDAV: &StorageObjectProviderInput{Enabled: &enabled},
	}); err == nil {
		t.Fatal("two enabled user provider types should be rejected")
	}
}

func TestStorageProviderConfigured(t *testing.T) {
	if !storageProviderConfigured(model.StorageProvider{
		Type: model.StorageProviderTypeS3, Endpoint: "https://s3.example.com", Bucket: "media", AccessKeyID: "key", SecretAccessKey: "secret",
	}) {
		t.Fatal("complete S3 provider should be configured")
	}

	webDAV := normalizeStorageProvider(model.StorageProvider{
		Type: model.StorageProviderTypeWebDAV, Endpoint: "https://dav.example.com", Username: "user", Password: "password",
	})
	if webDAV.PathPrefix != "canvas" {
		t.Fatalf("WebDAV default path prefix = %q, want canvas", webDAV.PathPrefix)
	}
	if !storageProviderConfigured(webDAV) {
		t.Fatal("complete WebDAV provider should be configured")
	}
	if storageProviderConfigured(model.StorageProvider{
		Type: model.StorageProviderTypeWebDAV, Endpoint: "https://dav.example.com",
	}) {
		t.Fatal("WebDAV provider without credentials should be incomplete")
	}
}

func TestCleanStoragePath(t *testing.T) {
	if got, err := cleanStoragePath("/infinite-canvas/user/file.png/"); err != nil || got != "infinite-canvas/user/file.png" {
		t.Fatalf("cleanStoragePath() = %q, %v", got, err)
	}
	for _, value := range []string{"", ".", "..", "a//b", "a/../b"} {
		if _, err := cleanStoragePath(value); err == nil {
			t.Fatalf("cleanStoragePath(%q) should fail", value)
		}
	}
}

func TestNewWebDAVClientValidatesEndpoint(t *testing.T) {
	for _, endpoint := range []string{"", "ftp://dav.example.com", "https://user:pass@dav.example.com", "https://dav.example.com/#fragment"} {
		if _, err := newWebDAVClient(model.StorageProvider{Endpoint: endpoint}); err == nil {
			t.Fatalf("newWebDAVClient(%q) should fail", endpoint)
		}
	}
	if _, err := newWebDAVClient(model.StorageProvider{Endpoint: "https://dav.example.com/webdav"}); err != nil {
		t.Fatalf("valid WebDAV endpoint should be accepted: %v", err)
	}
}

func TestNewS3RequestUsesAliyunOSSVirtualHostStyle(t *testing.T) {
	request, err := newS3Request(http.MethodPut, model.StorageProvider{
		Endpoint:        "https://oss-cn-hangzhou.aliyuncs.com",
		Region:          "auto",
		Bucket:          "media",
		AccessKeyID:     "key",
		SecretAccessKey: "secret",
	}, "canvas/image one.png", nil, 0)
	if err != nil {
		t.Fatalf("newS3Request() error = %v", err)
	}
	if got, want := request.URL.String(), "https://media.oss-cn-hangzhou.aliyuncs.com/canvas/image%20one.png"; got != want {
		t.Fatalf("request URL = %q, want %q", got, want)
	}
	if got := request.Header.Get("x-oss-s3-compat"); got != "true" {
		t.Fatalf("x-oss-s3-compat = %q, want true", got)
	}
	if !strings.Contains(request.Header.Get("Authorization"), "/cn-hangzhou/s3/aws4_request") {
		t.Fatalf("Authorization should use derived OSS region: %q", request.Header.Get("Authorization"))
	}
}

func TestNewS3RequestKeepsPathStyleForOtherEndpoints(t *testing.T) {
	request, err := newS3Request(http.MethodGet, model.StorageProvider{
		Endpoint:        "https://s3.example.com",
		Region:          "us-east-1",
		Bucket:          "media",
		AccessKeyID:     "key",
		SecretAccessKey: "secret",
	}, "canvas/image.png", nil, 0)
	if err != nil {
		t.Fatalf("newS3Request() error = %v", err)
	}
	if got, want := request.URL.String(), "https://s3.example.com/media/canvas/image.png"; got != want {
		t.Fatalf("request URL = %q, want %q", got, want)
	}
	if request.Header.Get("x-oss-s3-compat") != "" {
		t.Fatal("non-OSS request should not set x-oss-s3-compat")
	}
}

func TestAliyunOSSRegion(t *testing.T) {
	for endpoint, want := range map[string]string{
		"https://oss-cn-hangzhou.aliyuncs.com":              "cn-hangzhou",
		"https://oss-cn-shenzhen-internal.aliyuncs.com":     "cn-shenzhen",
		"https://media.oss-cn-beijing.aliyuncs.com":         "cn-beijing",
		"https://my-oss-files.oss-cn-hangzhou.aliyuncs.com": "cn-hangzhou",
	} {
		if got := aliyunOSSRegion(endpoint); got != want {
			t.Fatalf("aliyunOSSRegion(%q) = %q, want %q", endpoint, got, want)
		}
	}
	for _, endpoint := range []string{
		"https://oss-accelerate.aliyuncs.com",
		"https://oss-accelerate-overseas.aliyuncs.com",
	} {
		if got := aliyunOSSRegion(endpoint); got != "" {
			t.Fatalf("aliyunOSSRegion(%q) = %q, want empty for accelerate endpoint", endpoint, got)
		}
	}
}

func TestAliyunOSSAccelerateEndpointRequiresExplicitRegion(t *testing.T) {
	if _, err := newS3Request(http.MethodPut, model.StorageProvider{
		Endpoint:        "https://oss-accelerate.aliyuncs.com",
		Region:          "auto",
		Bucket:          "media",
		AccessKeyID:     "key",
		SecretAccessKey: "secret",
	}, "canvas/image.png", nil, 0); err == nil {
		t.Fatal("accelerate OSS endpoint with auto region should fail")
	}
	if _, err := newS3Request(http.MethodPut, model.StorageProvider{
		Endpoint:        "https://oss-accelerate.aliyuncs.com",
		Region:          "cn-hangzhou",
		Bucket:          "media",
		AccessKeyID:     "key",
		SecretAccessKey: "secret",
	}, "canvas/image.png", nil, 0); err != nil {
		t.Fatalf("accelerate OSS endpoint with explicit region should work: %v", err)
	}
}
