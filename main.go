package main

import (
	"log"
	"os"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/crane"
	"github.com/google/go-containerregistry/pkg/name"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Source struct {
		Image    string `yaml:"image"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"source"`
	Destination struct {
		Image    string `yaml:"image"`
		Username string `yaml:"username"`
		Password string `yaml:"password"`
	} `yaml:"destination"`
}

type multiAuthKeychain struct {
	srcAuth authn.Authenticator
	dstAuth authn.Authenticator
	srcRef  name.Reference
	dstRef  name.Reference
}

func (k *multiAuthKeychain) Resolve(target authn.Resource) (authn.Authenticator, error) {
	if target.RegistryStr() == k.srcRef.Context().Registry.Name() {
		return k.srcAuth, nil
	}
	if target.RegistryStr() == k.dstRef.Context().Registry.Name() {
		return k.dstAuth, nil
	}
	return authn.Anonymous, nil
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func main() {
	config, err := loadConfig("config.yaml")
	if err != nil {
		log.Fatal("加载配置文件失败:", err)
	}

	srcImage := config.Source.Image
	dstImage := config.Destination.Image

	srcAuth := authn.FromConfig(authn.AuthConfig{
		Username: config.Source.Username,
		Password: config.Source.Password,
	})

	dstAuth := authn.FromConfig(authn.AuthConfig{
		Username: config.Destination.Username,
		Password: config.Destination.Password,
	})

	srcRef, err := name.ParseReference(srcImage)
	if err != nil {
		log.Fatal("解析源镜像地址失败:", err)
	}

	dstRef, err := name.ParseReference(dstImage)
	if err != nil {
		log.Fatal("解析目标镜像地址失败:", err)
	}

	keychain := &multiAuthKeychain{
		srcAuth: srcAuth,
		dstAuth: dstAuth,
		srcRef:  srcRef,
		dstRef:  dstRef,
	}

	log.Println("开始迁移镜像:", srcImage, "->", dstImage)

	err = crane.Copy(srcImage, dstImage, crane.WithAuthFromKeychain(keychain))
	if err != nil {
		log.Fatal("迁移失败:", err)
	}

	log.Println("✅ 镜像迁移成功！")
}