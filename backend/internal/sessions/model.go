package sessions

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Session struct {
	ID        bson.ObjectID `bson:"_id,omitempty"`
	TokenHash string        `bson:"tokenHash" json:"-"`
	UserID    bson.ObjectID `bson:"userId"`
	CSRFToken string        `bson:"csrfToken" json:"-"`
	CreatedAt time.Time     `bson:"createdAt"`
	ExpiresAt time.Time     `bson:"expiresAt"`
}
