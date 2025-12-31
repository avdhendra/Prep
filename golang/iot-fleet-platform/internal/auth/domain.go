package auth

import "time"

type Tenant struct { ID string; Name string; CreatedAt time.Time }
type User struct { ID string; TenantID string; Email string; PasswordHash string; CreatedAt time.Time; Disabled bool }
type Role struct { ID string; TenantID string; Name string }
type Permission struct { ID string; Code string; Description string }
type UserRole struct { UserID string; RoleID string }
type APIKey struct { ID string; TenantID string; Name string; KeyHash string; CreatedAt time.Time }
type Session struct { ID string; UserID string; RefreshToken string; ExpiresAt time.Time }
