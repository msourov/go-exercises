package dependencyinjection

type AuthProvider interface {
	Authenticate(user, pass string)
}

func auth() {

}