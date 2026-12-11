package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"coursework/internal/auth"
	"coursework/internal/certificates"
	"coursework/internal/config"
	"coursework/internal/database"
	"coursework/internal/organizations"
	"coursework/internal/portfolio"
	"coursework/internal/security"
	"coursework/internal/users"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCertificateLifecycle(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		t.Skip("integration tests are disabled")
	}

	check := func(err error) {
		t.Helper()

		if err != nil {
			t.Fatal(err)
		}
	}

	cfg, err := config.Load()
	check(err)

	client, err := database.Connect(
		cfg.MongoURI,
		cfg.MongoUser,
		cfg.MongoPassword,
	)
	check(err)

	defer client.Disconnect(context.Background())

	db := client.Database(
		"coursework_test_" + bson.NewObjectID().Hex(),
	)

	defer func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := db.Drop(ctx); err != nil {
			t.Errorf("failed to remove test database: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	check(database.CreateIndexes(ctx, db))

	organizationRepo := organizations.NewRepository(db)
	userRepo := users.NewRepository(db)

	firstOrganization, err := organizationRepo.Ensure(
		ctx,
		organizations.Organization{
			Name: "Первая организация",
			Code: "first",
		},
	)
	check(err)

	secondOrganization, err := organizationRepo.Ensure(
		ctx,
		organizations.Organization{
			Name: "Вторая организация",
			Code: "second",
		},
	)
	check(err)

	password := "IntegrationTestPassword123"

	hash, err := security.HashPassword(password)
	check(err)

	testUsers := []users.User{
		{
			Email:          "issuer1@example.test",
			FullName:       "Первый сотрудник",
			PasswordHash:   hash,
			Role:           users.RoleIssuer,
			OrganizationID: firstOrganization.ID,
			CreatedAt:      time.Now().UTC(),
		},
		{
			Email:          "issuer2@example.test",
			FullName:       "Второй сотрудник",
			PasswordHash:   hash,
			Role:           users.RoleIssuer,
			OrganizationID: secondOrganization.ID,
			CreatedAt:      time.Now().UTC(),
		},
		{
			Email:         "graduate@example.test",
			FullName:      "Первый выпускник",
			PasswordHash:  hash,
			Role:          users.RoleGraduate,
			PortfolioSlug: "first-graduate",
			CreatedAt:     time.Now().UTC(),
		},
		{
			Email:         "graduate2@example.test",
			FullName:      "Второй выпускник",
			PasswordHash:  hash,
			Role:          users.RoleGraduate,
			PortfolioSlug: "second-graduate",
			CreatedAt:     time.Now().UTC(),
		},
	}

	for _, user := range testUsers {
		_, err := userRepo.Ensure(ctx, user)
		check(err)
	}

	srv := httptest.NewServer(NewRouter(db, false))
	defer srv.Close()

	newClient := func() *http.Client {
		jar, err := cookiejar.New(nil)
		check(err)

		return &http.Client{
			Jar:     jar,
			Timeout: 10 * time.Second,
		}
	}

	request := func(
		client *http.Client,
		method string,
		path string,
		csrf string,
		body any,
		expectedStatus int,
		result any,
	) {
		t.Helper()

		var data []byte

		if body != nil {
			data, err = json.Marshal(body)
			check(err)
		}

		req, err := http.NewRequest(
			method,
			srv.URL+path,
			bytes.NewReader(data),
		)
		check(err)

		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}

		res, err := client.Do(req)
		check(err)

		defer res.Body.Close()

		responseBody, err := io.ReadAll(res.Body)
		check(err)

		if res.StatusCode != expectedStatus {
			t.Fatalf(
				"%s %s: expected %d, got %d: %s",
				method,
				path,
				expectedStatus,
				res.StatusCode,
				responseBody,
			)
		}

		if result != nil {
			check(json.Unmarshal(responseBody, result))
		}

		t.Logf("%s %s: %d", method, path, res.StatusCode)
	}

	anonymous := newClient()

	request(
		anonymous, "GET", "/api/me",
		"", nil, 401, nil,
	)

	request(
		anonymous, "POST", "/api/login",
		"", auth.LoginRequest{
			Email:    "issuer1@example.test",
			Password: "wrong-password",
		}, 401, nil,
	)

	login := func(email string) (*http.Client, auth.MeResponse) {
		client := newClient()

		var result auth.MeResponse

		request(
			client, "POST", "/api/login",
			"", auth.LoginRequest{
				Email:    email,
				Password: password,
			}, 200, &result,
		)

		if result.CSRFToken == "" {
			t.Fatal("CSRF token is missing")
		}

		return client, result
	}

	issuer, issuerData := login("issuer1@example.test")
	issuer2, issuer2Data := login("issuer2@example.test")
	graduate, graduateData := login("graduate@example.test")
	graduate2, graduate2Data := login("graduate2@example.test")

	var currentUser auth.MeResponse

	request(
		issuer, "GET", "/api/me",
		"", nil, 200, &currentUser,
	)

	if currentUser.ID != issuerData.ID {
		t.Fatal("unexpected current user")
	}

	createBody := certificates.CreateRequest{
		GraduateEmail: "graduate@example.test",
		CourseName:    "Разработка веб-приложений на Go",
	}

	issuerPath := "/api/issuer/certificates"

	request(
		anonymous, "POST", issuerPath,
		"", createBody, 401, nil,
	)

	request(
		issuer, "POST", issuerPath,
		"", createBody, 403, nil,
	)

	request(
		issuer, "POST", issuerPath,
		"wrong-token", createBody, 403, nil,
	)

	request(
		graduate, "POST", issuerPath,
		graduateData.CSRFToken, createBody, 403, nil,
	)

	var certificate certificates.CertificateResponse

	request(
		issuer, "POST", issuerPath,
		issuerData.CSRFToken, createBody,
		201, &certificate,
	)

	if certificate.Status != certificates.StatusActive ||
		certificate.VisibleInPortfolio ||
		certificate.CourseName != createBody.CourseName {
		t.Fatal("unexpected certificate data")
	}

	var issuerCertificates []certificates.CertificateResponse

	request(
		issuer, "GET", issuerPath,
		"", nil, 200, &issuerCertificates,
	)

	if len(issuerCertificates) != 1 {
		t.Fatal("unexpected certificate count")
	}

	var foreignCertificates []certificates.CertificateResponse

	request(
		issuer2, "GET", issuerPath,
		"", nil, 200, &foreignCertificates,
	)

	if len(foreignCertificates) != 0 {
		t.Fatal("foreign organization certificates are visible")
	}

	verifyPath := "/api/verify/" + certificate.PublicID
	portfolioPath := "/api/portfolios/first-graduate"
	graduatePath := "/api/me/certificates"

	visibilityPath := graduatePath +
		"/" + certificate.ID + "/visibility"

	revokePath := issuerPath +
		"/" + certificate.ID + "/revoke"

	var publicCertificate certificates.PublicCertificateResponse

	request(
		anonymous, "GET", verifyPath,
		"", nil, 200, &publicCertificate,
	)

	if publicCertificate.Status != certificates.StatusActive {
		t.Fatal("certificate must be active")
	}

	var publicPortfolio portfolio.PortfolioResponse

	request(
		anonymous, "GET", portfolioPath,
		"", nil, 200, &publicPortfolio,
	)

	if len(publicPortfolio.Certificates) != 0 {
		t.Fatal("hidden certificate is publicly visible")
	}

	visible := map[string]bool{
		"visibleInPortfolio": true,
	}

	request(
		graduate2, "PATCH", visibilityPath,
		graduate2Data.CSRFToken, visible, 403, nil,
	)

	request(
		graduate, "PATCH", visibilityPath,
		"", visible, 403, nil,
	)

	request(
		graduate, "PATCH", visibilityPath,
		graduateData.CSRFToken, visible, 200, nil,
	)

	request(
		anonymous, "GET", portfolioPath,
		"", nil, 200, &publicPortfolio,
	)

	if len(publicPortfolio.Certificates) != 1 {
		t.Fatal("published certificate is missing")
	}

	request(
		issuer2, "POST", revokePath,
		issuer2Data.CSRFToken, nil, 403, nil,
	)

	request(
		issuer, "POST", revokePath,
		"", nil, 403, nil,
	)

	request(
		issuer, "POST", revokePath,
		issuerData.CSRFToken, nil, 200, nil,
	)

	request(
		anonymous, "GET", verifyPath,
		"", nil, 200, &publicCertificate,
	)

	if publicCertificate.Status != certificates.StatusRevoked ||
		publicCertificate.RevokedAt == nil {
		t.Fatal("certificate was not revoked")
	}

	request(
		anonymous, "GET", portfolioPath,
		"", nil, 200, &publicPortfolio,
	)

	if len(publicPortfolio.Certificates) != 0 {
		t.Fatal("revoked certificate is publicly visible")
	}

	var graduateCertificates []certificates.CertificateResponse

	request(
		graduate, "GET", graduatePath,
		"", nil, 200, &graduateCertificates,
	)

	if len(graduateCertificates) != 1 ||
		graduateCertificates[0].ID != certificate.ID ||
		graduateCertificates[0].Status != certificates.StatusRevoked {
		t.Fatal("revoked certificate is missing from graduate account")
	}

	request(
		issuer, "POST", revokePath,
		issuerData.CSRFToken, nil, 409, nil,
	)

	request(
		anonymous, "GET", "/api/verify/unknown",
		"", nil, 404, nil,
	)

	request(
		anonymous, "GET", "/api/portfolios/unknown",
		"", nil, 404, nil,
	)

	request(
		issuer, "POST", "/api/logout",
		"", nil, 403, nil,
	)

	request(
		issuer, "POST", "/api/logout",
		issuerData.CSRFToken, nil, 200, nil,
	)

	request(
		issuer, "GET", "/api/me",
		"", nil, 401, nil,
	)
}
