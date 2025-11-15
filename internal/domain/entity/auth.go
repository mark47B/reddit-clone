package entity

type JWTToken struct {
	Token string
}

type RefreshToken struct {
}

type UserClaims struct {
	ID       UserID
	Username string
}
