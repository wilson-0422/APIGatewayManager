package seed

import (
	"database/sql"
	"log"
	"time"

	"github.com/apigateway-manager/services"
)

func Run(db *sql.DB) {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		return
	}

	log.Println("执行种子数据初始化...")

	hash, _ := services.HashPassword("admin123")
	db.Exec("INSERT INTO users (username, password_hash, email, role, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"admin", hash, "admin@apigateway.local", "admin", 1, time.Now(), time.Now())

	hash, _ = services.HashPassword("user123")
	db.Exec("INSERT INTO users (username, password_hash, email, role, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"user", hash, "user@apigateway.local", "user", 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO upstream_services (name, description, protocol, host, port, health_check_path, health_check_interval, timeout, retries, is_active, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"用户服务", "用户认证和授权服务", "http", "localhost", 8081, "/health", 30, 30, 3, 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO upstream_services (name, description, protocol, host, port, health_check_path, health_check_interval, timeout, retries, is_active, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"订单服务", "订单处理和查询服务", "http", "localhost", 8082, "/health", 30, 60, 3, 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO upstream_services (name, description, protocol, host, port, health_check_path, health_check_interval, timeout, retries, is_active, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"商品服务", "商品信息管理服务", "http", "localhost", 8083, "/health", 30, 30, 3, 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO routes (name, path, method, service_id, strip_path, preserve_host, priority, is_active, description, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"用户列表", "/api/users", "GET", 1, 1, 0, 10, 1, "获取所有用户列表", time.Now(), time.Now())

	db.Exec(`INSERT INTO routes (name, path, method, service_id, strip_path, preserve_host, priority, is_active, description, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"用户登录", "/api/auth/login", "POST", 1, 1, 0, 10, 1, "用户登录接口", time.Now(), time.Now())

	db.Exec(`INSERT INTO routes (name, path, method, service_id, strip_path, preserve_host, priority, is_active, description, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"订单查询", "/api/orders", "GET", 2, 1, 0, 10, 1, "查询订单列表", time.Now(), time.Now())

	db.Exec(`INSERT INTO routes (name, path, method, service_id, strip_path, preserve_host, priority, is_active, description, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"创建订单", "/api/orders", "POST", 2, 1, 0, 10, 1, "创建新订单", time.Now(), time.Now())

	db.Exec(`INSERT INTO routes (name, path, method, service_id, strip_path, preserve_host, priority, is_active, description, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"商品列表", "/api/products", "GET", 3, 1, 0, 10, 1, "获取商品列表", time.Now(), time.Now())

	db.Exec(`INSERT INTO rate_limits (name, requests_per_second, requests_per_minute, burst_size, description, is_active, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?)`,
		"默认限流", 100, 1000, 200, "默认限流规则，适用于所有API", 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO rate_limits (name, requests_per_second, requests_per_minute, burst_size, description, is_active, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?)`,
		"严格限流", 10, 100, 20, "严格限流规则，适用于敏感接口", 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO auth_plugins (name, plugin_type, config_json, description, is_active, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?)`,
		"JWT认证", "jwt", `{"secret":"my-secret-key","algorithm":"HS256","expires_in":3600}`, "JWT Token认证插件，支持HS256算法", 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO auth_plugins (name, plugin_type, config_json, description, is_active, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?)`,
		"API Key认证", "api_key", `{"header_name":"X-API-Key","query_param":"api_key"}`, "API Key认证插件，支持Header和Query参数", 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO auth_plugins (name, plugin_type, config_json, description, is_active, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?)`,
		"Basic认证", "basic", `{"realm":"API Gateway"}`, "HTTP Basic认证插件", 1, time.Now(), time.Now())

	db.Exec(`INSERT INTO api_keys (name, key_value, user_id, rate_limit_id, is_active, expires_at, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?)`,
		"开发测试密钥", "ak-dev-test-key-001", 1, 1, 1, nil, time.Now(), time.Now())

	db.Exec(`INSERT INTO api_keys (name, key_value, user_id, rate_limit_id, is_active, expires_at, created_at, updated_at) VALUES 
		(?, ?, ?, ?, ?, ?, ?, ?)`,
		"生产环境密钥", "ak-prod-key-001", 1, 2, 1, nil, time.Now(), time.Now())

	for i := 0; i < 5; i++ {
		db.Exec(`INSERT INTO request_logs (route_id, api_key_id, method, path, status_code, latency_ms, client_ip, user_agent, request_body, response_body, is_error, error_message, created_at) VALUES 
			(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			1, 1, "GET", "/api/users", 200, 15+i*5, "192.168.1.100", "Mozilla/5.0", `{"page":1}`, `{"users":[]}`, 0, "", time.Now().Add(-time.Duration(i)*time.Hour))
	}

	log.Println("种子数据初始化完成")
}