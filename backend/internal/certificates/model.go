package certificates

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	StatusActive  = "active"
	StatusRevoked = "revoked"
)

type Certificate struct {
	ID                 bson.ObjectID `bson:"_id,omitempty"`
	PublicID           string        `bson:"publicId"`
	OrganizationID     bson.ObjectID `bson:"organizationId"`
	IssuerID           bson.ObjectID `bson:"issuerId"`
	GraduateID         bson.ObjectID `bson:"graduateId"`
	CourseName         string        `bson:"courseName"`
	IssuedAt           time.Time     `bson:"issuedAt"`
	Status             string        `bson:"status"`
	RevokedAt          *time.Time    `bson:"revokedAt,omitempty"`
	VisibleInPortfolio bool          `bson:"visibleInPortfolio"`
}
