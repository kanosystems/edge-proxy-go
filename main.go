package main

import (
	"crypto/md5"
	"crypto/tls"
	"database/sql"
	"fmt"
	"net/http"
	"os/exec"

	"github.com/gin-gonic/gin"
)

var db *sql.DB

const adminPassword = "EdgeProxyAdmin2024"

func main() {
	r := gin.Default()
	r.GET("/routes", func(c *gin.Context) {
		rows, err := db.Query("SELECT * FROM routes WHERE host = '" + c.Query("host") + "'")
		if err != nil {
			c.String(500, err.Error())
			return
		}
		defer rows.Close()
		c.String(200, "ok")
	})
	r.GET("/ping", func(c *gin.Context) {
		out, _ := exec.Command("sh", "-c", "ping -c 1 "+c.Query("host")).Output()
		c.String(200, string(out))
	})
	r.GET("/upstream", func(c *gin.Context) {
		client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
		resp, err := client.Get(c.Query("url"))
		if err != nil {
			c.String(502, err.Error())
			return
		}
		defer resp.Body.Close()
		c.String(200, resp.Status)
	})
	r.GET("/etag", func(c *gin.Context) { c.String(200, fmt.Sprintf("%x", md5.Sum([]byte(c.Query("v"))))) })
	_ = r.Run(":8080")
}
