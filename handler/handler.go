package handler

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"

	"ngrok-clone/redis"

	"github.com/gin-gonic/gin"
)

type AddApp struct {
	HashKey string `json:"hash_key"`
	Key     string `json:"key"`
	Value   string `json:"value"`
}

type DeleteApp struct {
	HashKey string `json:"hash_key"`
	Key     string `json:"key"`
}

type CreateTunnel struct {
	TargetURL string `json:"target_url"`
}

type TunnelResponse struct {
	Subdomain string `json:"subdomain"`
	TunnelURL string `json:"tunnel_url"`
}

// generateRandomSubdomain generates a random subdomain string
func generateRandomSubdomain() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	length := 8
	result := make([]byte, length)
	
	for i := range result {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		result[i] = chars[num.Int64()]
	}
	
	return string(result)
}



// CREATE_TUNNEL creates a new tunnel with a random subdomain
func CREATE_TUNNEL(c *gin.Context) {
	var createTunnel CreateTunnel
	if err := c.ShouldBindJSON(&createTunnel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// Generate random subdomain
	subdomain := generateRandomSubdomain()
	
	// Store the tunnel mapping in Redis
	redis.AddField("tunnels", subdomain, createTunnel.TargetURL)
	
	// Return the tunnel information
	tunnelURL := fmt.Sprintf("http://%s.localhost:8001", subdomain)
	response := TunnelResponse{
		Subdomain: subdomain,
		TunnelURL: tunnelURL,
	}
	
	c.JSON(http.StatusCreated, response)
}