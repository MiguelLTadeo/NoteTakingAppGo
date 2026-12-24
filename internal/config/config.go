package config

import "os"

type Config struct {
	Port            string
	StorageDir      string
	MaxUploadSize   string
	LanguageToolURL string
}

func Load() Config {
	srvPort := os.Getenv("PORT")
	if srvPort == "" {
		srvPort = "8080"
	}

	srvStorageDir := os.Getenv("STORAGE_DIR")
	if srvStorageDir == "" {
		srvStorageDir = "./data"
	}

	srvMaxUploadSize := os.Getenv("MAX_UPLOAD_SIZE")
	if srvMaxUploadSize == "" {
		srvMaxUploadSize = "1"
	}

	srvLanguageToolURL := os.Getenv("LANGUAGETOOL_URL")
	if srvLanguageToolURL == "" {
		srvLanguageToolURL = "https://api.languagetool.org/v2"
	}

	return Config{
		Port:            srvPort,
		StorageDir:      srvStorageDir,
		MaxUploadSize:   srvMaxUploadSize,
		LanguageToolURL: srvLanguageToolURL,
	}
}
