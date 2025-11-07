package inmemory

// type SessionStore struct {
// 	Sessions map[string]Session
// 	mu       sync.Mutex
// }

// func NewSessionStorage() *SessionRepository {

// }

// var (
// 	letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
// )

// func RandStringRunes(n int) string {
// 	b := make([]rune, n)
// 	for i := range b {
// 		b[i] = letterRunes[rand.Intn(len(letterRunes))]
// 	}
// 	return string(b)
// }

// func (cs *SessionStore) Add(s Session) {
// 	cs.mu.Lock()
// 	cs.Sessions = append(cs.Sessions, s)
// 	cs.mu.Unlock()
// }

// func (cs *SessionStore) Delete(s Session) {
// 	cs.mu.Lock()
// 	for i, s_ := range cs.Sessions {
// 		if s == s_ {
// 			cs.Sessions = append(cs.Sessions[:i], cs.Sessions[i:]...)
// 		}
// 	}
// 	cs.mu.Unlock()
// }
