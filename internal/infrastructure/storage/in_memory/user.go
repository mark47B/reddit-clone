package inmemory

// type UserStore struct {
// 	Users map[string]User
// 	mu    sync.Mutex
// }

// func (cu *UserStore) Add(u User) {
// 	cu.mu.Lock()
// 	cu.Users[u.ID] = u
// 	cu.mu.Unlock()
// }

// func (cu *UserStore) Exist(u User) bool {
// 	cu.mu.Lock()
// 	defer cu.mu.Unlock()
// 	_, ok := cu.Users[u.ID]
// 	if !ok {
// 		return false
// 	}
// 	return true
// }
