package main

import (
	"context"
	"fmt"
	"log"
	"net/http/httputil"
	"net/url"
	"strings"

	"ngrok-clone/handler"
	"ngrok-clone/redis"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

var ctx = context.Background()

func createProxy(target string) *httputil.ReverseProxy {
	url, err := url.Parse(target)
	if err != nil {
		log.Fatalf("Failed to parse target URL: %v", err)
	}

	return httputil.NewSingleHostReverseProxy(url)
}

func reverseProxyHandler(c *gin.Context) {
	host := c.Request.Host
	redis := redis.ConnectToRedis()
	defer redis.Close()

	// Check if it's a subdomain request (e.g., abc123.localhost:8001)
	if strings.Contains(host, ".") {
		subdomain := strings.Split(host, ".")[0]
		
		// Look up the subdomain in Redis
		targetURL, err := redis.HGet(ctx, "tunnels", subdomain).Result()
		if err != nil {
			log.Printf("Tunnel not found for subdomain: %s", subdomain)
			c.JSON(404, gin.H{"error": "Tunnel not found"})
			return
		}
		
		// Proxy the request to the target URL
		createProxy(targetURL).ServeHTTP(c.Writer, c.Request)
		return
	}

	// Fallback to path-based routing for backward compatibility
	path := c.Request.URL.Path
	res, err := redis.HGetAll(ctx, "reverse_proxy").Result()
	if err != nil {
		log.Fatalf("Could not retrieve hash: %v", err)
	}

	app := strings.Split(path, "/")[1]
	for app_name, link := range res {
		s := fmt.Sprintf("/%s", app_name)
		if app == app_name {
			c.Request.URL.Path = strings.TrimPrefix(path, s)
			createProxy(link).ServeHTTP(c.Writer, c.Request)
			return
		}
	}
	
	log.Println("No match")
	c.JSON(404, gin.H{"error": "App not found"})
	c.Abort()
}

func main() {
	godotenv.Load(".env")
	router := gin.Default()
	// Serve static files from ./static for /static/* requests
	router.Static("/static", "./static")
	router.NoRoute(reverseProxyHandler)
	router.POST("/create-tunnel", handler.CREATE_TUNNEL)

	port := "0.0.0.0:8001"
	log.Printf("Reverse proxy server is running on port %s", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}