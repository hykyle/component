package docker

import (
	"github.com/docker/docker/client"
)

// Config .
type Config struct {
	Host string `json:"host"`
	User string `json:"user"`
}

// New .
func New(host string) *client.Client {
	c, err := client.NewClientWithOpts(client.FromEnv, client.WithHost(host))
	if err != nil {
		panic(err)
	}
	return c
}
