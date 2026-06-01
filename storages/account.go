package storages

import "sync"

// Account represents a BMC user account.
type Account struct {
	ODataID   string `json:"@odata.id"`
	ODataType string `json:"@odata.type"`
	ID        string `json:"Id"`
	UserName  string `json:"UserName"`
	RoleID    string `json:"RoleId"`
	Enabled   bool   `json:"Enabled"`
	Locked    bool   `json:"Locked"`
	Password  string `json:"-"`
}

// AccountStore manages user accounts.
type AccountStore struct {
	mu       sync.RWMutex
	accounts map[string]*Account
}

func newAccountStore(adminUser, adminPass, adminRole string) *AccountStore {
	s := &AccountStore{accounts: make(map[string]*Account)}
	s.accounts[adminUser] = &Account{
		ODataID:   "/redfish/v1/AccountService/Accounts/" + adminUser,
		ODataType: "#ManagerAccount.v1_12_0.ManagerAccount",
		ID:        adminUser,
		UserName:  adminUser,
		RoleID:    adminRole,
		Password:  adminPass,
		Enabled:   true,
	}
	return s
}

func (s *AccountStore) Authenticate(user, pass string) *Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, acc := range s.accounts {
		if acc.UserName == user && acc.Password == pass && acc.Enabled {
			return acc
		}
	}
	return nil
}

func (s *AccountStore) Get(id string) *Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.accounts[id]
}

func (s *AccountStore) GetAll() []*Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Account, 0, len(s.accounts))
	for _, acc := range s.accounts {
		result = append(result, acc)
	}
	return result
}

func (s *AccountStore) Create(user, pass, role string) *Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	acc := &Account{
		ODataID:   "/redfish/v1/AccountService/Accounts/" + user,
		ODataType: "#ManagerAccount.v1_12_0.ManagerAccount",
		ID:        user,
		UserName:  user,
		Password:  pass,
		RoleID:    role,
		Enabled:   true,
	}
	s.accounts[user] = acc
	return acc
}

func (s *AccountStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accounts[id]; ok {
		delete(s.accounts, id)
		return true
	}
	return false
}
