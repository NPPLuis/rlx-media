package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

// eventWait is how long to wait for a Kafka event to reach the brands,
// designs, gallery or loyalty service before giving up.
const eventWait = 60 * time.Second

type session struct {
	User struct {
		ID string `json:"id"`
	} `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type brandView struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Role             string          `json:"role"`
	ShortDescription string          `json:"short_description"`
	HasLogo          bool            `json:"has_logo"`
	Colors           []color         `json:"colors"`
	Description      json.RawMessage `json:"description"`
}

type named struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type memberView struct {
	User struct {
		Email string `json:"email"`
	} `json:"user"`
	Role string `json:"role"`
}

type list[T any] struct {
	Data []T `json:"data"`
}

type seeder struct {
	cfg      config
	auth     *client
	brands   *client
	designs  *client
	gallery  *client
	loyalty  *client
	sessions map[string]session
}

func newSeeder(cfg config) *seeder {
	return &seeder{
		cfg:      cfg,
		auth:     newClient(cfg.AuthURL),
		brands:   newClient(cfg.BrandsURL),
		designs:  newClient(cfg.DesignsURL),
		gallery:  newClient(cfg.GalleryURL),
		loyalty:  newClient(cfg.LoyaltyURL),
		sessions: map[string]session{},
	}
}

func (s *seeder) run(ctx context.Context) error {
	defer s.logout()
	for _, a := range accounts {
		if err := s.ensureAccount(ctx, a); err != nil {
			return fmt.Errorf("account %s: %w", a.Email, err)
		}
	}
	for _, b := range brands {
		if err := s.ensureBrand(ctx, b); err != nil {
			return fmt.Errorf("brand %s: %w", b.Name, err)
		}
	}
	return nil
}

// ensureAccount signs in, or registers the account when it does not exist,
// and fills in the profile if it is still blank.
func (s *seeder) ensureAccount(ctx context.Context, a account) error {
	creds := map[string]string{"email": a.Email, "password": s.cfg.Password}
	var sess session
	err := s.auth.json(ctx, http.MethodPost, "/auth/login", creds, &sess)
	created := false
	if hasStatus(err, http.StatusUnauthorized) {
		creds["name"] = a.Name
		err = s.auth.json(ctx, http.MethodPost, "/auth/register", creds, &sess)
		if hasStatus(err, http.StatusConflict) {
			return errors.New("the email is registered with a different password; set SEED_PASSWORD to it")
		}
		created = true
	}
	if err != nil {
		return err
	}
	s.sessions[a.Email] = sess

	if created {
		profile := map[string]any{"bio": a.Bio, "is_private": a.Private}
		if err := s.auth.as(sess.AccessToken).json(ctx, http.MethodPatch, "/users/me", profile, nil); err != nil {
			return fmt.Errorf("profile: %w", err)
		}
	}
	slog.Info("account ready", "email", a.Email, "created", created)
	return nil
}

func (s *seeder) as(c *client, email string) *client {
	return c.as(s.sessions[email].AccessToken)
}

// ensureBrand finds the owner's brand by name or creates it, then adds
// whatever of its logo, texts, collaborators, files, designs and loyalty card
// is missing.
func (s *seeder) ensureBrand(ctx context.Context, b brand) error {
	owner := s.as(s.brands, b.Owner)
	var brands list[brandView]
	if err := owner.json(ctx, http.MethodGet, "/brands"+query(b.Name), nil, &brands); err != nil {
		return err
	}
	var found *brandView
	for i := range brands.Data {
		if brands.Data[i].Name == b.Name && brands.Data[i].Role == "owner" {
			found = &brands.Data[i]
			break
		}
	}
	created := false
	if found == nil {
		found = &brandView{}
		body := map[string]any{"name": b.Name, "short_description": b.Short, "colors": b.Colors}
		if err := owner.json(ctx, http.MethodPost, "/brands", body, found); err != nil {
			return err
		}
		created = true
	}
	path := "/brands/" + found.ID

	var detail brandView
	if err := owner.json(ctx, http.MethodGet, path, nil, &detail); err != nil {
		return err
	}
	patch := missingFields(b, detail)
	if len(patch) > 0 {
		if err := owner.json(ctx, http.MethodPatch, path, patch, nil); err != nil {
			return fmt.Errorf("update: %w", err)
		}
	}
	if !detail.HasLogo {
		if err := owner.upload(ctx, http.MethodPut, path+"/logo", "logo.svg", logoSVG(b), nil); err != nil {
			return fmt.Errorf("logo: %w", err)
		}
	}
	slog.Info("brand ready", "brand", b.Name, "created", created)

	if err := s.ensureCollaborators(ctx, b, path); err != nil {
		return err
	}
	files, err := s.ensureFiles(ctx, b, path)
	if err != nil {
		return err
	}
	designs, err := s.ensureDesigns(ctx, b, found.ID, files)
	if err != nil {
		return err
	}
	if err := s.ensureTemplates(ctx, b, designs); err != nil {
		return err
	}
	return s.ensureLoyalty(ctx, b, found.ID, created)
}

// missingFields returns the brand fields that are still empty, so a run that
// stopped halfway is completed without overwriting later edits.
func missingFields(b brand, detail brandView) map[string]any {
	patch := map[string]any{}
	if detail.ShortDescription == "" {
		patch["short_description"] = b.Short
	}
	if len(detail.Colors) == 0 {
		patch["colors"] = b.Colors
	}
	if d := bytes.TrimSpace(detail.Description); len(d) == 0 || string(d) == "null" || string(d) == "[]" {
		patch["description"] = b.Description
	}
	return patch
}

func (s *seeder) ensureCollaborators(ctx context.Context, b brand, path string) error {
	owner := s.as(s.brands, b.Owner)
	var members list[memberView]
	if err := owner.json(ctx, http.MethodGet, path+"/collaborators?per_page=100", nil, &members); err != nil {
		return err
	}
	present := map[string]bool{}
	for _, m := range members.Data {
		present[m.User.Email] = true
	}
	for _, c := range b.Collaborators {
		if present[c.Email] {
			continue
		}
		body := map[string]string{"email": c.Email, "role": c.Role}
		// The brands service knows an account only once its registration
		// event has arrived, so a fresh account can be "not found" briefly.
		err := waitFor(ctx, eventWait, func() error {
			return owner.json(ctx, http.MethodPost, path+"/collaborators", body, nil)
		})
		if err != nil {
			return fmt.Errorf("collaborator %s: %w", c.Email, err)
		}
		slog.Info("collaborator added", "brand", b.Name, "email", c.Email, "role", c.Role)
	}
	return nil
}

// ensureFiles uploads the files the brand does not have yet and returns the
// resource ID of every sample file by name.
func (s *seeder) ensureFiles(ctx context.Context, b brand, path string) (map[string]string, error) {
	var resources list[named]
	if err := s.as(s.brands, b.Owner).json(ctx, http.MethodGet, path+"/resources?per_page=100", nil, &resources); err != nil {
		return nil, err
	}
	ids := map[string]string{}
	for _, r := range resources.Data {
		if _, seen := ids[r.Name]; !seen {
			ids[r.Name] = r.ID
		}
	}
	for _, f := range b.Files {
		if _, ok := ids[f.Name]; ok {
			continue
		}
		content, err := fileContent(b, f)
		if err != nil {
			return nil, fmt.Errorf("file %s: %w", f.Name, err)
		}
		var r named
		if err := s.as(s.brands, f.By).upload(ctx, http.MethodPost, path+"/resources", f.Name, content, &r); err != nil {
			return nil, fmt.Errorf("file %s: %w", f.Name, err)
		}
		ids[f.Name] = r.ID
		slog.Info("file uploaded", "brand", b.Name, "file", f.Name)
	}
	return ids, nil
}

// ensureDesigns creates the designs the brand does not have yet and returns
// the ID of every sample design by name.
func (s *seeder) ensureDesigns(ctx context.Context, b brand, brandID string, files map[string]string) (map[string]string, error) {
	path := "/brands/" + brandID + "/designs"
	ids := map[string]string{}
	for _, d := range b.Designs {
		author := s.as(s.designs, d.By)
		// The designs service learns about the brand and its members from
		// brand events, so it answers 404 until they have arrived.
		var existing list[named]
		err := waitFor(ctx, eventWait, func() error {
			return author.json(ctx, http.MethodGet, path+"?per_page=100&q="+url.QueryEscape(d.Name), nil, &existing)
		})
		if err != nil {
			return nil, fmt.Errorf("design %s: %w", d.Name, err)
		}
		if id := idOf(existing.Data, d.Name); id != "" {
			ids[d.Name] = id
			continue
		}
		w, h := d.Layout.size()
		body := map[string]any{
			"name":     d.Name,
			"width":    w,
			"height":   h,
			"document": document(b, d, brandID, files[d.Image]),
		}
		var created named
		err = waitFor(ctx, eventWait, func() error {
			return author.json(ctx, http.MethodPost, path, body, &created)
		})
		if err != nil {
			return nil, fmt.Errorf("design %s: %w", d.Name, err)
		}
		ids[d.Name] = created.ID
		slog.Info("design created", "brand", b.Name, "design", d.Name)
	}
	return ids, nil
}

type designView struct {
	Width    int             `json:"width"`
	Height   int             `json:"height"`
	Document json.RawMessage `json:"document"`
}

// ensureTemplates publishes the sample designs that are meant for the
// gallery and are not published yet, the way the Design app does: it reads
// the design as it is now and sends it to the gallery. Likes are added only
// to a template this run published, so a like taken back later stays gone.
func (s *seeder) ensureTemplates(ctx context.Context, b brand, designs map[string]string) error {
	for _, d := range b.Designs {
		if d.Template == nil {
			continue
		}
		var design designView
		if err := s.as(s.designs, d.By).json(ctx, http.MethodGet, "/designs/"+designs[d.Name], nil, &design); err != nil {
			return fmt.Errorf("template %s: %w", d.Template.Title, err)
		}
		body := map[string]any{
			"design_id":   designs[d.Name],
			"title":       d.Template.Title,
			"description": d.Template.Description,
			"category":    d.Template.Category,
			"tags":        d.Template.Tags,
			"width":       design.Width,
			"height":      design.Height,
			"document":    design.Document,
		}
		var published named
		// The gallery learns about the design from its event, so it
		// answers 404 design_not_found until that has arrived.
		err := waitFor(ctx, eventWait, func() error {
			return s.as(s.gallery, d.By).json(ctx, http.MethodPost, "/templates", body, &published)
		})
		if hasCode(err, "already_published") {
			continue
		}
		if err != nil {
			return fmt.Errorf("template %s: %w", d.Template.Title, err)
		}
		slog.Info("template published", "brand", b.Name, "template", d.Template.Title)
		for _, email := range d.Template.Likes {
			if err := s.as(s.gallery, email).json(ctx, http.MethodPut, "/templates/"+published.ID+"/like", nil, nil); err != nil {
				return fmt.Errorf("template %s, like by %s: %w", d.Template.Title, email, err)
			}
		}
	}
	return nil
}

// idOf returns the ID of the item with exactly this name, or "".
func idOf(items []named, name string) string {
	for _, item := range items {
		if item.Name == name {
			return item.ID
		}
	}
	return ""
}

// logout revokes the refresh tokens the run created.
func (s *seeder) logout() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for email, sess := range s.sessions {
		body := map[string]string{"refresh_token": sess.RefreshToken}
		if err := s.auth.json(ctx, http.MethodPost, "/auth/logout", body, nil); err != nil {
			slog.Warn("logout failed", "email", email, "error", err)
		}
	}
}
