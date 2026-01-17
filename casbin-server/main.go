package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/casbin/casbin/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type EnforceRequest struct {
	Subject string `json:"subject"`
	Object  string `json:"object"`
	Action  string `json:"action"`
}

type PolicyRequest struct {
	Policy []string `json:"policy"`
}

type RoleRequest struct {
	User string `json:"user"`
	Role string `json:"role"`
}

var (
	enforcer *casbin.Enforcer
	driver   neo4j.DriverWithContext
)

func main() {
	var err error

	// Casbin enforcer 초기화
	enforcer, err = casbin.NewEnforcer("model.conf", "policy.csv")
	if err != nil {
		log.Fatal("Failed to create enforcer:", err)
	}

	// Neo4j 연결
	neo4jURI := getEnv("NEO4J_URI", "bolt://localhost:7687")
	neo4jUser := getEnv("NEO4J_USER", "neo4j")
	neo4jPassword := getEnv("NEO4J_PASSWORD", "password123")

	driver, err = neo4j.NewDriverWithContext(neo4jURI, neo4j.BasicAuth(neo4jUser, neo4jPassword, ""))
	if err != nil {
		log.Fatal("Failed to connect to Neo4j:", err)
	}
	defer driver.Close(nil)

	// Gin 서버 설정
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// 권한 체크 엔드포인트
	r.POST("/enforce", handleEnforce)

	// 정책 관리
	r.GET("/policies", handleGetPolicies)
	r.POST("/policies", handleAddPolicy)
	r.DELETE("/policies", handleRemovePolicy)

	// 역할 관리
	r.GET("/roles", handleGetRoles)
	r.POST("/roles", handleAddRole)
	r.DELETE("/roles", handleRemoveRole)

	// 그래프 데이터
	r.GET("/graph", handleGetGraph)

	log.Println("Casbin server starting on :8081")
	if err := r.Run(":8081"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func handleEnforce(c *gin.Context) {
	var req EnforceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	allowed, err := enforcer.Enforce(req.Subject, req.Object, req.Action)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"allowed": allowed})
}

func handleGetPolicies(c *gin.Context) {
	policies := enforcer.GetPolicy()
	c.JSON(http.StatusOK, gin.H{"policies": policies})
}

func handleAddPolicy(c *gin.Context) {
	var req PolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	added, err := enforcer.AddPolicy(req.Policy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if added {
		enforcer.SavePolicy()
		syncToNeo4j()
	}

	c.JSON(http.StatusOK, gin.H{"added": added})
}

func handleRemovePolicy(c *gin.Context) {
	var req PolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	removed, err := enforcer.RemovePolicy(req.Policy)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if removed {
		enforcer.SavePolicy()
		syncToNeo4j()
	}

	c.JSON(http.StatusOK, gin.H{"removed": removed})
}

func handleGetRoles(c *gin.Context) {
	roles := enforcer.GetGroupingPolicy()
	c.JSON(http.StatusOK, gin.H{"roles": roles})
}

func handleAddRole(c *gin.Context) {
	var req RoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	added, err := enforcer.AddGroupingPolicy(req.User, req.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if added {
		enforcer.SavePolicy()
		syncToNeo4j()
	}

	c.JSON(http.StatusOK, gin.H{"added": added})
}

func handleRemoveRole(c *gin.Context) {
	var req RoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	removed, err := enforcer.RemoveGroupingPolicy(req.User, req.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if removed {
		enforcer.SavePolicy()
		syncToNeo4j()
	}

	c.JSON(http.StatusOK, gin.H{"removed": removed})
}

func handleGetGraph(c *gin.Context) {
	ctx := c.Request.Context()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	result, err := session.Run(ctx,
		`MATCH (n) 
		OPTIONAL MATCH (n)-[r]->(m)
		RETURN n, r, m`,
		nil)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	nodes := make(map[string]interface{})
	links := []interface{}{}

	for result.Next(ctx) {
		record := result.Record()

		if node, ok := record.Get("n"); ok && node != nil {
			n := node.(neo4j.Node)
			nodes[fmt.Sprintf("%d", n.GetId())] = map[string]interface{}{
				"id":    fmt.Sprintf("%d", n.GetId()),
				"label": n.Labels[0],
				"props": n.Props,
			}
		}

		if rel, ok := record.Get("r"); ok && rel != nil {
			r := rel.(neo4j.Relationship)
			links = append(links, map[string]interface{}{
				"source": fmt.Sprintf("%d", r.StartId),
				"target": fmt.Sprintf("%d", r.EndId),
				"type":   r.Type,
			})
		}

		if node, ok := record.Get("m"); ok && node != nil {
			n := node.(neo4j.Node)
			nodes[fmt.Sprintf("%d", n.GetId())] = map[string]interface{}{
				"id":    fmt.Sprintf("%d", n.GetId()),
				"label": n.Labels[0],
				"props": n.Props,
			}
		}
	}

	nodeList := []interface{}{}
	for _, node := range nodes {
		nodeList = append(nodeList, node)
	}

	c.JSON(http.StatusOK, gin.H{
		"nodes": nodeList,
		"links": links,
	})
}

func syncToNeo4j() {
	ctx := context.Background()
	session := driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: "neo4j"})
	defer session.Close(ctx)

	// Clear existing graph
	session.Run(ctx, "MATCH (n) DETACH DELETE n", nil)

	// Add policies
	policies := enforcer.GetPolicy()
	for _, policy := range policies {
		query := `
			MERGE (r:Role {name: $role})
			MERGE (o:Object {name: $object})
			MERGE (r)-[:CAN {action: $action}]->(o)
		`
		session.Run(ctx, query, map[string]interface{}{
			"role":   policy[0],
			"object": policy[1],
			"action": policy[2],
		})
	}

	// Add roles
	roles := enforcer.GetGroupingPolicy()
	for _, role := range roles {
		query := `
			MERGE (u:User {name: $user})
			MERGE (r:Role {name: $role})
			MERGE (u)-[:HAS_ROLE]->(r)
		`
		session.Run(ctx, query, map[string]interface{}{
			"user": role[0],
			"role": role[1],
		})
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
