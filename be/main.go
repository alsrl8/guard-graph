package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type Organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type User struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	OrgID   string `json:"org_id"`
	Role    string `json:"role"`
	Blocked bool   `json:"blocked"`
}

type Document struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	OrgID     string    `json:"org_id"`
	OwnerID   string    `json:"owner_id"`
	CreatedAt time.Time `json:"created_at"`
}

type EnforceRequest struct {
	Subject string `json:"subject"`
	Object  string `json:"object"`
	Action  string `json:"action"`
}

type EnforceResponse struct {
	Allowed bool `json:"allowed"`
}

var (
	driver          neo4j.DriverWithContext
	casbinServerURL string
)

func main() {
	var err error

	// Neo4j 연결
	neo4jURI := getEnv("NEO4J_URI", "bolt://localhost:7687")
	neo4jUser := getEnv("NEO4J_USER", "neo4j")
	neo4jPassword := getEnv("NEO4J_PASSWORD", "password123")

	driver, err = neo4j.NewDriverWithContext(neo4jURI, neo4j.BasicAuth(neo4jUser, neo4jPassword, ""))
	if err != nil {
		log.Fatal("Failed to connect to Neo4j:", err)
	}
	defer driver.Close(context.Background())

	casbinServerURL = getEnv("CASBIN_SERVER_URL", "http://localhost:8081")

	// 초기 데이터 생성
	initializeData()

	// Gin 서버 설정
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// Organization 엔드포인트
	r.GET("/organizations", getOrganizations)
	r.POST("/organizations", createOrganization)

	// User 엔드포인트
	r.GET("/users", getUsers)
	r.POST("/users", createUser)
	r.PUT("/users/:id/role", updateUserRole)
	r.PUT("/users/:id/block", blockUser)

	// Document 엔드포인트
	r.GET("/documents", getDocuments)
	r.POST("/documents", createDocument)
	r.GET("/documents/:id", getDocument)
	r.PUT("/documents/:id", updateDocument)
	r.DELETE("/documents/:id", deleteDocument)

	// 통계
	r.GET("/stats", getStats)

	log.Println("Backend server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func initializeData() {
	ctx := context.Background()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	// Check if data exists
	result, _ := session.Run(ctx, "MATCH (o:Organization) RETURN count(o) as count", nil)
	if result.Next(ctx) {
		count, _ := result.Record().Get("count")
		if count.(int64) > 0 {
			return // Data already exists
		}
	}

	// Create organizations
	orgs := []map[string]interface{}{
		{"id": uuid.New().String(), "name": "Acme Corp"},
		{"id": uuid.New().String(), "name": "TechStart Inc"},
	}

	for _, org := range orgs {
		session.Run(ctx, `
			CREATE (o:Organization {id: $id, name: $name, created_at: datetime()})
		`, org)
	}

	// Create users
	users := []map[string]interface{}{
		{"id": "alice", "name": "Alice Admin", "email": "alice@acme.com", "org_id": orgs[0]["id"], "role": "admin", "blocked": false},
		{"id": "bob", "name": "Bob Manager", "email": "bob@acme.com", "org_id": orgs[0]["id"], "role": "manager", "blocked": false},
		{"id": "charlie", "name": "Charlie Editor", "email": "charlie@techstart.com", "org_id": orgs[1]["id"], "role": "editor", "blocked": false},
		{"id": "david", "name": "David Viewer", "email": "david@techstart.com", "org_id": orgs[1]["id"], "role": "viewer", "blocked": false},
	}

	for _, user := range users {
		session.Run(ctx, `
			MATCH (o:Organization {id: $org_id})
			CREATE (u:User {id: $id, name: $name, email: $email, role: $role, blocked: $blocked})
			CREATE (u)-[:BELONGS_TO]->(o)
		`, user)
	}

	// Create documents
	docs := []map[string]interface{}{
		{"id": uuid.New().String(), "title": "Q4 Financial Report", "content": "Quarterly financial report...", "org_id": orgs[0]["id"], "owner_id": "alice"},
		{"id": uuid.New().String(), "title": "Product Roadmap 2024", "content": "Product development plan...", "org_id": orgs[0]["id"], "owner_id": "bob"},
		{"id": uuid.New().String(), "title": "Tech Architecture", "content": "System architecture overview...", "org_id": orgs[1]["id"], "owner_id": "charlie"},
	}

	for _, doc := range docs {
		session.Run(ctx, `
			MATCH (o:Organization {id: $org_id})
			MATCH (u:User {id: $owner_id})
			CREATE (d:Document {id: $id, title: $title, content: $content, created_at: datetime()})
			CREATE (d)-[:BELONGS_TO]->(o)
			CREATE (u)-[:OWNS]->(d)
		`, doc)
	}
}

func getOrganizations(c *gin.Context) {
	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	result, err := session.Run(ctx, `
		MATCH (o:Organization)
		RETURN o.id as id, o.name as name, o.created_at as created_at
		ORDER BY o.created_at DESC
	`, nil)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	orgs := []Organization{}
	for result.Next(ctx) {
		record := result.Record()
		id, _ := record.Get("id")
		name, _ := record.Get("name")
		createdAt, _ := record.Get("created_at")

		orgs = append(orgs, Organization{
			ID:        id.(string),
			Name:      name.(string),
			CreatedAt: createdAt.(time.Time),
		})
	}

	c.JSON(http.StatusOK, orgs)
}

func createOrganization(c *gin.Context) {
	var org Organization
	if err := c.ShouldBindJSON(&org); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	org.ID = uuid.New().String()
	org.CreatedAt = time.Now()

	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		CREATE (o:Organization {id: $id, name: $name, created_at: datetime()})
	`, map[string]interface{}{
		"id":   org.ID,
		"name": org.Name,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, org)
}

func getUsers(c *gin.Context) {
	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	result, err := session.Run(ctx, `
		MATCH (u:User)-[:BELONGS_TO]->(o:Organization)
		RETURN u.id as id, u.name as name, u.email as email, u.role as role, u.blocked as blocked, o.id as org_id
		ORDER BY u.name
	`, nil)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	users := []User{}
	for result.Next(ctx) {
		record := result.Record()
		id, _ := record.Get("id")
		name, _ := record.Get("name")
		email, _ := record.Get("email")
		role, _ := record.Get("role")
		blocked, _ := record.Get("blocked")
		orgID, _ := record.Get("org_id")

		users = append(users, User{
			ID:      id.(string),
			Name:    name.(string),
			Email:   email.(string),
			Role:    role.(string),
			Blocked: blocked.(bool),
			OrgID:   orgID.(string),
		})
	}

	c.JSON(http.StatusOK, users)
}

func createUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.ID = uuid.New().String()

	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		MATCH (o:Organization {id: $org_id})
		CREATE (u:User {id: $id, name: $name, email: $email, role: $role, blocked: $blocked})
		CREATE (u)-[:BELONGS_TO]->(o)
	`, map[string]interface{}{
		"id":      user.ID,
		"name":    user.Name,
		"email":   user.Email,
		"org_id":  user.OrgID,
		"role":    user.Role,
		"blocked": user.Blocked,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Add role to Casbin
	addRoleToCasbin(user.ID, user.Role)

	c.JSON(http.StatusCreated, user)
}

func updateUserRole(c *gin.Context) {
	userID := c.Param("id")
	var req struct {
		Role string `json:"role"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	// Get old role
	result, _ := session.Run(ctx, `
		MATCH (u:User {id: $id})
		RETURN u.role as old_role
	`, map[string]interface{}{"id": userID})

	var oldRole string
	if result.Next(ctx) {
		role, _ := result.Record().Get("old_role")
		oldRole = role.(string)
	}

	// Update role in Neo4j
	_, err := session.Run(ctx, `
		MATCH (u:User {id: $id})
		SET u.role = $role
	`, map[string]interface{}{
		"id":   userID,
		"role": req.Role,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update Casbin
	removeRoleFromCasbin(userID, oldRole)
	addRoleToCasbin(userID, req.Role)

	c.JSON(http.StatusOK, gin.H{"message": "Role updated"})
}

func blockUser(c *gin.Context) {
	userID := c.Param("id")
	var req struct {
		Blocked bool `json:"blocked"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		MATCH (u:User {id: $id})
		SET u.blocked = $blocked
	`, map[string]interface{}{
		"id":      userID,
		"blocked": req.Blocked,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User block status updated"})
}

func getDocuments(c *gin.Context) {
	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	result, err := session.Run(ctx, `
		MATCH (d:Document)-[:BELONGS_TO]->(o:Organization)
		MATCH (u:User)-[:OWNS]->(d)
		RETURN d.id as id, d.title as title, d.content as content, d.created_at as created_at, o.id as org_id, u.id as owner_id
		ORDER BY d.created_at DESC
	`, nil)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	docs := []Document{}
	for result.Next(ctx) {
		record := result.Record()
		id, _ := record.Get("id")
		title, _ := record.Get("title")
		content, _ := record.Get("content")
		createdAt, _ := record.Get("created_at")
		orgID, _ := record.Get("org_id")
		ownerID, _ := record.Get("owner_id")

		docs = append(docs, Document{
			ID:        id.(string),
			Title:     title.(string),
			Content:   content.(string),
			OrgID:     orgID.(string),
			OwnerID:   ownerID.(string),
			CreatedAt: createdAt.(time.Time),
		})
	}

	c.JSON(http.StatusOK, docs)
}

func createDocument(c *gin.Context) {
	var doc Document
	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check permission
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	allowed := checkPermission(userID, "document", "write")
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	doc.ID = uuid.New().String()
	doc.CreatedAt = time.Now()

	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		MATCH (o:Organization {id: $org_id})
		MATCH (u:User {id: $owner_id})
		CREATE (d:Document {id: $id, title: $title, content: $content, created_at: datetime()})
		CREATE (d)-[:BELONGS_TO]->(o)
		CREATE (u)-[:OWNS]->(d)
	`, map[string]interface{}{
		"id":       doc.ID,
		"title":    doc.Title,
		"content":  doc.Content,
		"org_id":   doc.OrgID,
		"owner_id": doc.OwnerID,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, doc)
}

func getDocument(c *gin.Context) {
	docID := c.Param("id")

	// Check permission
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	allowed := checkPermission(userID, "document", "read")
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	result, err := session.Run(ctx, `
		MATCH (d:Document {id: $id})-[:BELONGS_TO]->(o:Organization)
		MATCH (u:User)-[:OWNS]->(d)
		RETURN d.id as id, d.title as title, d.content as content, d.created_at as created_at, o.id as org_id, u.id as owner_id
	`, map[string]interface{}{"id": docID})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !result.Next(ctx) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
		return
	}

	record := result.Record()
	id, _ := record.Get("id")
	title, _ := record.Get("title")
	content, _ := record.Get("content")
	createdAt, _ := record.Get("created_at")
	orgID, _ := record.Get("org_id")
	ownerID, _ := record.Get("owner_id")

	doc := Document{
		ID:        id.(string),
		Title:     title.(string),
		Content:   content.(string),
		OrgID:     orgID.(string),
		OwnerID:   ownerID.(string),
		CreatedAt: createdAt.(time.Time),
	}

	c.JSON(http.StatusOK, doc)
}

func updateDocument(c *gin.Context) {
	docID := c.Param("id")
	var doc Document

	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check permission
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	allowed := checkPermission(userID, "document", "write")
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		MATCH (d:Document {id: $id})
		SET d.title = $title, d.content = $content
	`, map[string]interface{}{
		"id":      docID,
		"title":   doc.Title,
		"content": doc.Content,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Document updated"})
}

func deleteDocument(c *gin.Context) {
	docID := c.Param("id")

	// Check permission
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	allowed := checkPermission(userID, "document", "delete")
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	_, err := session.Run(ctx, `
		MATCH (d:Document {id: $id})
		DETACH DELETE d
	`, map[string]interface{}{"id": docID})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Document deleted"})
}

func getStats(c *gin.Context) {
	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	result, _ := session.Run(ctx, `
		MATCH (o:Organization) WITH count(o) as org_count
		MATCH (u:User) WITH org_count, count(u) as user_count
		MATCH (d:Document)
		RETURN org_count, user_count, count(d) as doc_count
	`, nil)

	stats := map[string]int64{
		"organizations": 0,
		"users":         0,
		"documents":     0,
	}

	if result.Next(ctx) {
		record := result.Record()
		orgCount, _ := record.Get("org_count")
		userCount, _ := record.Get("user_count")
		docCount, _ := record.Get("doc_count")

		stats["organizations"] = orgCount.(int64)
		stats["users"] = userCount.(int64)
		stats["documents"] = docCount.(int64)
	}

	c.JSON(http.StatusOK, stats)
}

func checkPermission(subject, object, action string) bool {
	reqBody := EnforceRequest{
		Subject: subject,
		Object:  object,
		Action:  action,
	}

	jsonData, _ := json.Marshal(reqBody)
	resp, err := http.Post(casbinServerURL+"/enforce", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Failed to check permission: %v", err)
		return false
	}
	defer resp.Body.Close()

	var result EnforceResponse
	json.NewDecoder(resp.Body).Decode(&result)

	return result.Allowed
}

func addRoleToCasbin(user, role string) {
	reqBody := map[string]string{
		"user": user,
		"role": role,
	}

	jsonData, _ := json.Marshal(reqBody)
	http.Post(casbinServerURL+"/roles", "application/json", bytes.NewBuffer(jsonData))
}

func removeRoleFromCasbin(user, role string) {
	reqBody := map[string]string{
		"user": user,
		"role": role,
	}

	jsonData, _ := json.Marshal(reqBody)
	client := &http.Client{}
	req, _ := http.NewRequest("DELETE", casbinServerURL+"/roles", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	client.Do(req)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
