package config

import (
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
)

var SecretKey string

type Config struct {
	BindAddr    string
	URLPrefix   string
	StoragePath string
	DSN         string
	SecretKey   string
}

func ValidateBaseURL(url string) string {
	if len(url) > 0 && url[len(url)-1] != '/' {
		return url + "/"
	}
	return url
}

func Load() *Config {
	urlPrefix := flag.String("b", "http://localhost:8080/", "Shortener server URL prefix")
	bind := flag.String("a", "[::]:8080", "host:port")
	storagePath := flag.String("f", "", "/path/to/fs/backend/storage")
	postgresDSN := flag.String("d", "", "postgresql://[user[:password]@][netloc][:port][/dbname][?param1=value1&...]")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `Usage: %s [OPTIONS ...]

If -f is specified FSBackend is used. MapBackend is used otherwise.
`, os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()
	bindAddr := *bind
	if v := os.Getenv("SERVER_ADDRESS"); v != "" {
		host, portStr, err := net.SplitHostPort(v)
		if err == nil {
			port, err := strconv.Atoi(portStr)
			if err == nil {
				bindAddr = host + ":" + strconv.Itoa(port)
			}
		}
	}
	if v := os.Getenv("BASE_URL"); v != "" {
		u, err := url.Parse(v)
		if err != nil {
			*urlPrefix = ValidateBaseURL(*urlPrefix)
		} else {
			*urlPrefix = ValidateBaseURL(u.String())
		}
	} else {
		*urlPrefix = ValidateBaseURL(*urlPrefix)
	}
	if v := os.Getenv("FILE_STORAGE_PATH"); v != "" {
		*storagePath = v
	}
	dsn := *postgresDSN
	if v := os.Getenv("DATABASE_DSN"); v != "" {
		dsn = v
	}
	secret := os.Getenv("SECRET_KEY")
	if secret == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			secret = "fallback-secret-key-please-change"
		} else {
			secret = base64.RawURLEncoding.EncodeToString(b)
		}
	}
	SecretKey = secret
	return &Config{
		BindAddr:    bindAddr,
		URLPrefix:   *urlPrefix,
		StoragePath: *storagePath,
		DSN:         dsn,
		SecretKey:   SecretKey,
	}
}
