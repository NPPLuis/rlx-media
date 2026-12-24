package handlers

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestTeamPhonesOverHTTP(t *testing.T) {
	a := newAPI(t)
	brand, owner, editor, _ := a.brand("Northwind Coffee")
	if status, body := a.do("PUT", "/brands/"+brand+"/program", owner, programBody(`,"stamps_required":3,"daily_limit":null`)); status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	devices := "/brands/" + brand + "/team-devices"
	a.refused(http.StatusForbidden, "forbidden", "POST", devices, editor, `{"name":"Bar"}`)
	for _, body := range []string{`{}`, `{"name":"  "}`, `{"name":"` + strings.Repeat("a", 41) + `"}`} {
		a.refused(http.StatusUnprocessableEntity, "validation_failed", "POST", devices, owner, body)
	}
	status, invited := a.do("POST", devices, owner, `{"name":"Bar"}`)
	link, _ := invited["invite_url"].(string)
	code, ok := strings.CutPrefix(link, "https://cards.example.com/scan/")
	if status != http.StatusCreated || !ok || invited["device"].(object)["joined_at"] != nil || invited["device"].(object)["invite_expires_at"] == nil {
		t.Fatalf("invite: %d %v", status, invited)
	}
	a.refused(http.StatusNotFound, "invite_not_found", "POST", "/public/team-devices", "", `{"code":"nonsense"}`)
	status, joined := a.do("POST", "/public/team-devices", "", `{"code":"`+code+`"}`)
	secret, _ := joined["token"].(string)
	if status != http.StatusOK || secret == "" || secret == code {
		t.Fatalf("join: %d %v", status, joined)
	}
	a.refused(http.StatusNotFound, "invite_not_found", "POST", "/public/team-devices", "", `{"code":"`+code+`"}`)

	phone := func(method, path, body string, headers ...string) (int, object) {
		return a.do(method, path, "", body, append([]string{"Authorization", "Device " + secret}, headers...)...)
	}
	status, me := phone("GET", "/team", "")
	if status != http.StatusOK || me["name"] != "Bar" || me["brand_name"] != "Northwind Coffee" || me["program_status"] != "active" {
		t.Fatalf("phone: %d %v", status, me)
	}
	card, _ := a.customer("northwind-coffee", "Maria")
	status, seen := phone("GET", "/team/cards/"+card, "")
	if _, history := seen["events"]; status != http.StatusOK || seen["first_name"] != "Maria" || history {
		t.Fatalf("card: %d %v", status, seen)
	}
	status, stamped := phone("POST", "/team/cards/"+card+"/stamps", `{"count":3}`, key()...)
	if status != http.StatusCreated || stamped["card"].(object)["unused_rewards"] != 1.0 {
		t.Fatalf("stamp: %d %v", status, stamped)
	}
	status, given := phone("POST", "/team/cards/"+card+"/claims", "", key()...)
	if status != http.StatusCreated {
		t.Fatalf("claim: %d %v", status, given)
	}
	if status, body := phone("POST", "/team/card-events/"+given["event"].(object)["id"].(string)+"/undo", ""); status != http.StatusOK {
		t.Fatalf("undo: %d %v", status, body)
	}
	status, mine := a.do("POST", "/brands/"+brand+"/cards/"+card+"/stamps", editor, `{"count":1}`, key()...)
	if status != http.StatusCreated {
		t.Fatalf("stamp: %d %v", status, mine)
	}
	if status, body := phone("POST", "/team/card-events/"+mine["event"].(object)["id"].(string)+"/undo", ""); status != http.StatusForbidden || errorCode(body) != "not_yours" {
		t.Fatalf("undo another's: %d %v", status, body)
	}

	// The history names the phone, and leaves members to those who know them.
	status, details := a.do("GET", "/brands/"+brand+"/cards/"+card, owner, "")
	history, _ := details["events"].([]any)
	if status != http.StatusOK || len(history) != 3 || history[0].(object)["actor_name"] != nil || history[1].(object)["actor_name"] != "Bar" {
		t.Fatalf("history: %d %v", status, details)
	}

	// Its token opens nothing but /team, and an account's does not open that.
	for _, route := range [][2]string{{"GET", "/brands/" + brand + "/program"}, {"GET", "/brands/" + brand + "/cards"}, {"GET", devices}, {"DELETE", "/brands/" + brand + "/cards/" + card}, {"GET", "/capabilities"}} {
		if status, body := phone(route[0], route[1], ""); status != http.StatusUnauthorized {
			t.Errorf("%v with the token of a phone: %d %v", route, status, body)
		}
	}
	a.refused(http.StatusUnauthorized, "unauthenticated", "GET", "/team", owner, "")
	a.refused(http.StatusUnauthorized, "unauthenticated", "GET", "/team", "", "")
	if status, body := a.do("GET", "/team", "", "", "Authorization", "Device nonsense"); status != http.StatusUnauthorized || errorCode(body) != "invalid_token" {
		t.Errorf("a token that never was: %d %v", status, body)
	}

	status, list := a.do("GET", devices, owner, "")
	rows, _ := list["data"].([]any)
	if status != http.StatusOK || len(rows) != 1 || rows[0].(object)["name"] != "Bar" || rows[0].(object)["last_used_at"] == nil || rows[0].(object)["invite_expires_at"] != nil {
		t.Fatalf("list: %d %v", status, list)
	}
	for _, secretField := range []string{"token", "token_hash", "invite_hash"} {
		if _, ok := rows[0].(object)[secretField]; ok {
			t.Errorf("the list shows %s", secretField)
		}
	}
	a.refused(http.StatusNotFound, "device_not_found", "DELETE", devices+"/"+uuid.NewString(), owner, "")
	a.refused(http.StatusNotFound, "device_not_found", "DELETE", devices+"/x", owner, "")
	if status, body := a.do("DELETE", devices+"/"+rows[0].(object)["id"].(string), owner, ""); status != http.StatusNoContent {
		t.Fatalf("remove: %d %v", status, body)
	}
	if status, body := phone("GET", "/team", ""); status != http.StatusUnauthorized || errorCode(body) != "invalid_token" {
		t.Fatalf("a removed phone: %d %v", status, body)
	}
}
