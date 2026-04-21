package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {

	connStr := "host=localhost port=5432 user=hypercore password=hypercore_password dbname=hypercore sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("✅ Database connected successfully!")

	r := gin.Default()

	// Health Check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "up",
			"service": "HyperCore API",
		})
	})

	r.POST("/users", func(c *gin.Context) {
		var user struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}

		if err := c.BindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		query := `INSERT INTO users (name, email) VALUES ($1, $2)`
		_, err := db.Exec(query, user.Name, user.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "User created"})
	})

	r.GET("/users", func(c *gin.Context) {
		rows, err := db.Query(`SELECT id, name, email, created_at FROM users`)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var users []gin.H

		for rows.Next() {
			var id, name, email string
			var createdAt string

			if err := rows.Scan(&id, &name, &email, &createdAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			users = append(users, gin.H{
				"id":         id,
				"name":       name,
				"email":      email,
				"created_at": createdAt,
			})
		}

		c.JSON(http.StatusOK, users)
	})

	r.POST("/hosts", func(c *gin.Context) {
		var host struct {
			Name      string `json:"name"`
			IPAddress string `json:"ip_address"`
		}

		if err := c.BindJSON(&host); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input"})
			return
		}

		query := `INSERT INTO hosts (name, ip_address) VALUES ($1, $2)`
		_, err := db.Exec(query, host.Name, host.IPAddress)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"message": "Host registered"})
	})

	r.GET("/hosts", func(c *gin.Context) {
		rows, err := db.Query(`SELECT id, name, ip_address, status, created_at FROM hosts`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var hosts []gin.H

		for rows.Next() {
			var id, name, ip, status, createdAt string
			rows.Scan(&id, &name, &ip, &status, &createdAt)

			hosts = append(hosts, gin.H{
				"id":         id,
				"name":       name,
				"ip_address": ip,
				"status":     status,
				"created_at": createdAt,
			})
		}

		c.JSON(200, hosts)
	})

	r.POST("/vms", func(c *gin.Context) {
		var vm struct {
			HostID   string `json:"host_id"`
			Name     string `json:"name"`
			CPU      int    `json:"cpu"`
			MemoryMB int    `json:"memory_mb"`
		}

		if err := c.BindJSON(&vm); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input"})
			return
		}

		query := `INSERT INTO vms (host_id, name, cpu, memory_mb) VALUES ($1, $2, $3, $4)`
		_, err := db.Exec(query, vm.HostID, vm.Name, vm.CPU, vm.MemoryMB)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"message": "VM created"})
	})

	r.GET("/vms", func(c *gin.Context) {
		rows, err := db.Query(`SELECT id, host_id, name, cpu, memory_mb, status, created_at FROM vms`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var vms []gin.H

		for rows.Next() {
			var id, hostID, name, status, createdAt string
			var cpu, memory int

			rows.Scan(&id, &hostID, &name, &cpu, &memory, &status, &createdAt)

			vms = append(vms, gin.H{
				"id":         id,
				"host_id":    hostID,
				"name":       name,
				"cpu":        cpu,
				"memory_mb":  memory,
				"status":     status,
				"created_at": createdAt,
			})
		}

		c.JSON(200, vms)
	})

	r.PATCH("/vms/:id/start", func(c *gin.Context) {
		vmID := c.Param("id")

		query := `UPDATE vms SET status='running' WHERE id=$1`
		result, err := db.Exec(query, vmID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			c.JSON(404, gin.H{"error": "VM not found"})
			return
		}

		c.JSON(200, gin.H{"message": "VM started"})
	})

	r.PATCH("/vms/:id/stop", func(c *gin.Context) {
		vmID := c.Param("id")

		query := `UPDATE vms SET status='stopped' WHERE id=$1`
		result, err := db.Exec(query, vmID)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			c.JSON(404, gin.H{"error": "VM not found"})
			return
		}

		c.JSON(200, gin.H{"message": "VM stopped"})
	})

	r.POST("/projects", func(c *gin.Context) {
		var project struct {
			UserID string `json:"user_id"`
			Name   string `json:"name"`
		}

		if err := c.BindJSON(&project); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input"})
			return
		}

		query := `INSERT INTO projects (user_id, name) VALUES ($1, $2)`
		_, err := db.Exec(query, project.UserID, project.Name)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"message": "Project created"})
	})

	r.GET("/projects", func(c *gin.Context) {
		rows, err := db.Query(`SELECT id, user_id, name, created_at FROM projects`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var projects []gin.H

		for rows.Next() {
			var id, userID, name string
			var createdAt string

			err := rows.Scan(&id, &userID, &name, &createdAt)
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}

			projects = append(projects, gin.H{
				"id":         id,
				"user_id":    userID,
				"name":       name,
				"created_at": createdAt,
			})
		}

		c.JSON(200, projects)
	})

	r.POST("/environments", func(c *gin.Context) {
		var env struct {
			ProjectID string `json:"project_id"`
			Name      string `json:"name"`
		}

		if err := c.BindJSON(&env); err != nil {
			c.JSON(400, gin.H{"error": "Invalid input"})
			return
		}

		query := `INSERT INTO environments (project_id, name) VALUES ($1, $2)`
		_, err := db.Exec(query, env.ProjectID, env.Name)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"message": "Environment created"})
	})

	r.GET("/environments", func(c *gin.Context) {
		rows, err := db.Query(`SELECT id, project_id, name, created_at FROM environments`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var environments []gin.H

		for rows.Next() {
			var id, projectID, name string
			var createdAt string

			err := rows.Scan(&id, &projectID, &name, &createdAt)
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}

			environments = append(environments, gin.H{
				"id":         id,
				"project_id": projectID,
				"name":       name,
				"created_at": createdAt,
			})
		}

		c.JSON(200, environments)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting HyperCore API on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
}
# the full code generated by antigravity