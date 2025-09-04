package dependencyinjection

import "fmt"

type Store interface {
	Save(name string)
}

type DB struct{}
func (d DB) Save(name string) { fmt.Println("Saving to DB:", name) }

type Redis struct{}
func (r Redis) Save(name string) { fmt.Println("Saving to Redis:", name) }

type UserService struct {
	store Store
}

func NewUserService(store Store) *UserService{
	return &UserService{store: store}
}

func (s *UserService) SaveUser(name string) {
	s.store.Save(name)
}

func main() {
	serviceDB := NewUserService(DB{})
	serviceDB.SaveUser("Sourov")

	serviceRedis := NewUserService(Redis{})
	serviceRedis.SaveUser("Sam")
}
