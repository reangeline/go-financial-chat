package contract_security

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(plain, hash string) error
}
