package config

import (
	"sync"

	"github.com/spf13/viper"
)

var (
	store *FileStore
	load  sync.Once
	mu    sync.Mutex
)

type FileStore struct {
	*viper.Viper
}

type Option func(*FileStore)

func WithViper(viper *viper.Viper) Option {
	return func(fs *FileStore) {
		fs.Viper = viper
	}
}

func WithLoadEnv() Option {
	return func(fs *FileStore) {
		fs.AutomaticEnv()
	}
}

func WithFilePath(path string) Option {
	return func(fs *FileStore) {
		fs.SetConfigFile(path)
	}
}

func WithDefault(defaults map[string]any) Option {
	return func(fs *FileStore) {
		for k, v := range defaults {
			fs.SetDefault(k, v)
		}
	}
}

func init() {
	load.Do(func() {
		// Option default
		if store == nil {
			store = NewFileStore(WithLoadEnv())
		}
	})
}

func GetStore() *FileStore {
	mu.Lock()
	defer mu.Unlock()
	return store
}

func SetStore(fs *FileStore) {
	store = fs
}

func NewFileStore(options ...Option) *FileStore {
	fs := &FileStore{
		Viper: viper.New(),
	}
	for _, option := range options {
		option(fs)
	}
	return fs
}

func (f *FileStore) Load() error {
	return f.Viper.ReadInConfig()
}

func (f *FileStore) Save() error {
	return f.Viper.WriteConfig()
}

func (f *FileStore) WithDefault(data map[string]any) {
	for k, v := range data {
		f.SetDefault(k, v)
	}
}
