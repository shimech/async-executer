package client

import (
	"math/rand"
	"time"
)

type Client struct {
	callback func()
	rps      int
	minRatio float64
	maxRatio float64
}

func NewClient(callback func(), rps int, minRatio float64, maxRatio float64) *Client {
	return &Client{
		callback: callback,
		rps:      rps,
		minRatio: minRatio,
		maxRatio: maxRatio,
	}
}

func (c *Client) Start() {
	go func() {
		for {
			c.callback()
			c.sleep()
		}
	}()
}

func (c *Client) calculateDuration() time.Duration {
	ratio := rand.Float64()*(c.maxRatio-c.minRatio) + c.minRatio
	duration := 1 / (float64(c.rps) * ratio)
	return time.Duration(duration) * time.Second
}

func (c *Client) sleep() {
	duration := c.calculateDuration()
	time.Sleep(duration)
}
