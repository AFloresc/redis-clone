package acl

import (
	"testing"
)

func TestNewACL(t *testing.T) {
	acl := NewACL()
	if acl == nil {
		t.Fatal("NewACL returned nil")
	}
	if _, ok := acl.users["default"]; !ok {
		t.Fatal("default user not created")
	}
}

func TestAuthenticateDefault(t *testing.T) {
	acl := NewACL()

	if !acl.Authenticate("default", "") {
		t.Error("expected default user with empty password to authenticate")
	}
}

func TestAuthenticateNonExistent(t *testing.T) {
	acl := NewACL()

	if acl.Authenticate("nonexistent", "pass") {
		t.Error("expected non-existent user to not authenticate")
	}
}

func TestAuthenticateDisabledUser(t *testing.T) {
	acl := NewACL()
	acl.users["disabled"] = &ACLUser{
		Username: "disabled",
		Password: "pass",
		Enabled:  false,
	}

	if acl.Authenticate("disabled", "pass") {
		t.Error("expected disabled user to not authenticate")
	}
}

func TestAuthenticateWithPassword(t *testing.T) {
	acl := NewACL()
	acl.users["admin"] = &ACLUser{
		Username: "admin",
		Password: "secret",
		Enabled:  true,
	}

	if !acl.Authenticate("admin", "secret") {
		t.Error("expected correct password to authenticate")
	}

	if acl.Authenticate("admin", "wrong") {
		t.Error("expected wrong password to not authenticate")
	}
}

func TestRequireAuthNoPassword(t *testing.T) {
	acl := NewACL()

	if !acl.RequireAuth("") {
		t.Error("expected no auth required when no password set")
	}
}

func TestRequireAuthWithPassword(t *testing.T) {
	acl := NewACL()
	acl.users["default"].Password = "secret"

	if acl.RequireAuth("") {
		t.Error("expected auth required when password set")
	}

	if !acl.RequireAuth("secret") {
		t.Error("expected correct password to pass")
	}
}

func TestSetPassword(t *testing.T) {
	acl := NewACL()

	err := acl.SetPassword("default", "newpass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !acl.Authenticate("default", "newpass") {
		t.Error("expected new password to work")
	}
}

func TestSetPasswordNonExistent(t *testing.T) {
	acl := NewACL()

	err := acl.SetPassword("nonexistent", "pass")
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
}

func TestCreateUser(t *testing.T) {
	acl := NewACL()

	err := acl.CreateUser("admin", "pass123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	user, err := acl.GetUser("admin")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.Username != "admin" {
		t.Errorf("expected username 'admin', got %q", user.Username)
	}
	if !user.Enabled {
		t.Error("expected new user to be enabled")
	}
}

func TestCreateUserDuplicate(t *testing.T) {
	acl := NewACL()

	err := acl.CreateUser("admin", "pass")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	err = acl.CreateUser("admin", "pass2")
	if err == nil {
		t.Fatal("expected error for duplicate user")
	}
}

func TestDeleteUser(t *testing.T) {
	acl := NewACL()
	acl.CreateUser("admin", "pass")

	err := acl.DeleteUser("admin")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = acl.GetUser("admin")
	if err == nil {
		t.Fatal("expected error for deleted user")
	}
}

func TestDeleteDefaultUser(t *testing.T) {
	acl := NewACL()

	err := acl.DeleteUser("default")
	if err == nil {
		t.Fatal("expected error when deleting default user")
	}
}

func TestDeleteNonExistent(t *testing.T) {
	acl := NewACL()

	err := acl.DeleteUser("nonexistent")
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
}

func TestListUsers(t *testing.T) {
	acl := NewACL()
	acl.CreateUser("user1", "pass1")
	acl.CreateUser("user2", "pass2")

	users := acl.ListUsers()
	if len(users) != 3 {
		t.Errorf("expected 3 users, got %d", len(users))
	}
}

func TestGetUser(t *testing.T) {
	acl := NewACL()

	user, err := acl.GetUser("default")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user.Username != "default" {
		t.Errorf("expected 'default', got %q", user.Username)
	}
}

func TestGetUserNonExistent(t *testing.T) {
	acl := NewACL()

	_, err := acl.GetUser("nonexistent")
	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
}

func TestCanAccessCommand(t *testing.T) {
	acl := NewACL()

	if !acl.CanAccessCommand("default", "GET") {
		t.Error("expected default user to access GET")
	}

	if !acl.CanAccessCommand("default", "ANYCOMMAND") {
		t.Error("expected default user with * to access any command")
	}
}

func TestCanAccessCommandNonExistent(t *testing.T) {
	acl := NewACL()

	if acl.CanAccessCommand("nonexistent", "GET") {
		t.Error("expected non-existent user to not access commands")
	}
}

func TestCanAccessCommandDisabled(t *testing.T) {
	acl := NewACL()
	acl.users["disabled"] = &ACLUser{
		Username: "disabled",
		Enabled:  false,
		Commands: []string{"*"},
	}

	if acl.CanAccessCommand("disabled", "GET") {
		t.Error("expected disabled user to not access commands")
	}
}

func TestCanAccessCommandRestricted(t *testing.T) {
	acl := NewACL()
	acl.users["limited"] = &ACLUser{
		Username: "limited",
		Enabled:  true,
		Commands: []string{"GET", "SET"},
	}

	if !acl.CanAccessCommand("limited", "GET") {
		t.Error("expected limited user to access GET")
	}

	if acl.CanAccessCommand("limited", "DEL") {
		t.Error("expected limited user to not access DEL")
	}
}

func TestCanAccessChannel(t *testing.T) {
	acl := NewACL()

	if !acl.CanAccessChannel("default", "test") {
		t.Error("expected default user to access any channel")
	}
}

func TestCanAccessChannelNonExistent(t *testing.T) {
	acl := NewACL()

	if acl.CanAccessChannel("nonexistent", "test") {
		t.Error("expected non-existent user to not access channels")
	}
}

func TestCanAccessChannelDisabled(t *testing.T) {
	acl := NewACL()
	acl.users["disabled"] = &ACLUser{
		Username: "disabled",
		Enabled:  false,
		Channels: []string{"*"},
	}

	if acl.CanAccessChannel("disabled", "test") {
		t.Error("expected disabled user to not access channels")
	}
}

func TestCanAccessChannelRestricted(t *testing.T) {
	acl := NewACL()
	acl.users["limited"] = &ACLUser{
		Username: "limited",
		Enabled:  true,
		Channels: []string{"public", "notifications"},
	}

	if !acl.CanAccessChannel("limited", "public") {
		t.Error("expected limited user to access public channel")
	}

	if acl.CanAccessChannel("limited", "private") {
		t.Error("expected limited user to not access private channel")
	}
}

func TestCanAccessKey(t *testing.T) {
	acl := NewACL()

	if !acl.CanAccessKey("default", "anykey") {
		t.Error("expected default user to access any key")
	}
}

func TestCanAccessKeyNonExistent(t *testing.T) {
	acl := NewACL()

	if acl.CanAccessKey("nonexistent", "key") {
		t.Error("expected non-existent user to not access keys")
	}
}

func TestCanAccessKeyDisabled(t *testing.T) {
	acl := NewACL()
	acl.users["disabled"] = &ACLUser{
		Username: "disabled",
		Enabled:  false,
		Keys:     []string{"*"},
	}

	if acl.CanAccessKey("disabled", "key") {
		t.Error("expected disabled user to not access keys")
	}
}

func TestCanAccessKeyRestricted(t *testing.T) {
	acl := NewACL()
	acl.users["limited"] = &ACLUser{
		Username: "limited",
		Enabled:  true,
		Keys:     []string{"public:data"},
	}

	if !acl.CanAccessKey("limited", "public:data") {
		t.Error("expected limited user to access public:data")
	}

	if acl.CanAccessKey("limited", "private:data") {
		t.Error("expected limited user to not access private:data")
	}
}

func TestPermissionConstants(t *testing.T) {
	if PermRead != 1 {
		t.Errorf("expected PermRead=1, got %d", PermRead)
	}
	if PermWrite != 2 {
		t.Errorf("expected PermWrite=2, got %d", PermWrite)
	}
	if PermAdmin != 4 {
		t.Errorf("expected PermAdmin=4, got %d", PermAdmin)
	}
	if PermAll != 7 {
		t.Errorf("expected PermAll=7, got %d", PermAll)
	}
}
