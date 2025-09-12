package contract_auth

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(plain, hash string) error
}
