package config

import "os"

type Config struct {
	ServerAddr string
	ContentDir string
}
func Load() Config{
	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	contentDir := os.Getenv("CONTENT_DIR")
	if contentDir == "" {
		contentDir = "./content"
	}
	return Config{
		ServerAddr: addr,
		ContentDir: contentDir,
	}
}