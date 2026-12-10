package users

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	RoleIssuer   = "issuer"
	RoleGraduate = "graduate"
)

type User struct {
	ID             bson.ObjectID `bson:"_id,omitempty"`
	Email          string        `bson:"email"`
	FullName       string        `bson:"fullName"`
	PasswordHash   string        `bson:"passwordHash" json:"-"`
	Role           string        `bson:"role"`
	OrganizationID bson.ObjectID `bson:"organizationId,omitempty"`
	PortfolioSlug  string        `bson:"portfolioSlug,omitempty"`
	CreatedAt      time.Time     `bson:"createdAt"`
}
