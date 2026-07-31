package acl

import (
	"fmt"
	"sync"
)

type Permission int

const (
	PermRead     Permission = 1
	PermWrite    Permission = 2
	PermAdmin    Permission = 4
	PermAll      Permission = 7
)

type ACLUser struct {
	Username    string
	Password    string
	Enabled     bool
	Permissions Permission
	Commands    []string
	Channels    []string
	Keys        []string
}

type ACL struct {
	mu    sync.RWMutex
	users map[string]*ACLUser
}

func NewACL() *ACL {
	acl := &ACL{
		users: make(map[string]*ACLUser),
	}
	acl.users["default"] = &ACLUser{
		Username:    "default",
		Password:    "",
		Enabled:     true,
		Permissions: PermAll,
		Commands:    []string{"*"},
		Channels:    []string{"*"},
		Keys:        []string{"*"},
	}
	return acl
}

func (a *ACL) Authenticate(username, password string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	user, ok := a.users[username]
	if !ok {
		return false
	}

	if !user.Enabled {
		return false
	}

	if user.Password == "" {
		return true
	}

	return user.Password == password
}

func (a *ACL) RequireAuth(password string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	defaultUser, ok := a.users["default"]
	if !ok {
		return true
	}

	if defaultUser.Password == "" {
		return true
	}

	return defaultUser.Password == password
}

func (a *ACL) SetPassword(username, password string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	user, ok := a.users[username]
	if !ok {
		return fmt.Errorf("user %s does not exist", username)
	}

	user.Password = password
	return nil
}

func (a *ACL) CreateUser(username, password string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if _, ok := a.users[username]; ok {
		return fmt.Errorf("user %s already exists", username)
	}

	a.users[username] = &ACLUser{
		Username:    username,
		Password:    password,
		Enabled:     true,
		Permissions: PermRead | PermWrite,
		Commands:    []string{"*"},
		Channels:    []string{"*"},
		Keys:        []string{"*"},
	}
	return nil
}

func (a *ACL) DeleteUser(username string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if username == "default" {
		return fmt.Errorf("the default user cannot be removed")
	}

	if _, ok := a.users[username]; !ok {
		return fmt.Errorf("user %s does not exist", username)
	}

	delete(a.users, username)
	return nil
}

func (a *ACL) ListUsers() []string {
	a.mu.RLock()
	defer a.mu.RUnlock()

	users := make([]string, 0, len(a.users))
	for username := range a.users {
		users = append(users, username)
	}
	return users
}

func (a *ACL) GetUser(username string) (*ACLUser, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	user, ok := a.users[username]
	if !ok {
		return nil, fmt.Errorf("user %s does not exist", username)
	}
	return user, nil
}

func (a *ACL) CanAccessCommand(username, cmd string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	user, ok := a.users[username]
	if !ok {
		return false
	}

	if !user.Enabled {
		return false
	}

	for _, c := range user.Commands {
		if c == "*" || c == cmd {
			return true
		}
	}
	return false
}

func (a *ACL) CanAccessChannel(username, channel string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	user, ok := a.users[username]
	if !ok {
		return false
	}

	if !user.Enabled {
		return false
	}

	for _, ch := range user.Channels {
		if ch == "*" || ch == channel {
			return true
		}
	}
	return false
}

func (a *ACL) CanAccessKey(username, key string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()

	user, ok := a.users[username]
	if !ok {
		return false
	}

	if !user.Enabled {
		return false
	}

	for _, k := range user.Keys {
		if k == "*" || k == key {
			return true
		}
	}
	return false
}
