package globals

import "testing"

// The numeric value of an operation is part of the contract: compiled scripts
// and the other modules carry it. A new operation goes at the end of the list,
// so the values below, those of v1.1.101, never change.
func TestStatementOpValuesDoNotShift(t *testing.T) {
	cases := []struct {
		op   StatementOp
		want int
		name string
	}{
		{NOP, 0, "nop"},
		{BrowserOpen, 1, "browserOpen"},
		{CAP_Connect, 429, "capsule::connect"},
		{CAP_CapsuleTransform, 436, "capsule::capsuleTransform"},
		{BrowserPressKeysOn, 440, "browserPressKeysOn"},
		{BrowserSetTypingDelay, 441, "browserSetTypingDelay"},
	}
	for _, c := range cases {
		if int(c.op) != c.want {
			t.Errorf("%s = %d, want %d", c.name, int(c.op), c.want)
		}
		if c.op.String() != c.name {
			t.Errorf("StatementOp(%d).String() = %q, want %q", c.want, c.op.String(), c.name)
		}
	}
}

// EGL-1 (BL-277): the six Keychain operations follow the last operation of
// v1.1.101, in this order, with these names.
func TestKeychainOps(t *testing.T) {
	cases := []struct {
		op   StatementOp
		want int
		name string
	}{
		{KCH_GetKey, 442, "keychain::getKey"},
		{KCH_KeyExists, 443, "keychain::keyExists"},
		{KCH_GetPersonalKey, 444, "keychain::getPersonalKey"},
		{KCH_PersonalKeyExists, 445, "keychain::personalKeyExists"},
		{KCH_GetOrganizationKey, 446, "keychain::getOrganizationKey"},
		{KCH_OrganizationKeyExists, 447, "keychain::organizationKeyExists"},
	}
	for _, c := range cases {
		if int(c.op) != c.want {
			t.Errorf("%s = %d, want %d", c.name, int(c.op), c.want)
		}
		if c.op.String() != c.name {
			t.Errorf("StatementOp(%d).String() = %q, want %q", c.want, c.op.String(), c.name)
		}
	}
}

// EGL-2 (BL-295): the modifier click follows the last operation of v1.1.102.
func TestBrowserModifierClickOp(t *testing.T) {
	if int(BrowserModifierClick) != 448 {
		t.Errorf("BrowserModifierClick = %d, want 448", int(BrowserModifierClick))
	}
	if BrowserModifierClick.String() != "browserModifierClick" {
		t.Errorf("StatementOp(448).String() = %q, want %q", BrowserModifierClick.String(), "browserModifierClick")
	}
}

// BL-333: the four Webhook operations follow the last operation of v1.1.103,
// in this order, with these names; the WEBHOOK handle type follows CAPSULE.
func TestWebhookOps(t *testing.T) {
	for _, c := range []struct {
		op   StatementOp
		want int
		name string
	}{
		{WHK_Create, 449, "webhook::create"},
		{WHK_Run, 450, "webhook::run"},
		{WHK_Login, 451, "webhook::login"},
		{WHK_Logout, 452, "webhook::logout"},
	} {
		if int(c.op) != c.want {
			t.Errorf("%s = %d, want %d", c.name, int(c.op), c.want)
		}
		if c.op.String() != c.name {
			t.Errorf("StatementOp(%d).String() = %q, want %q", c.want, c.op.String(), c.name)
		}
	}
	if int(WEBHOOK) != 43 || int(CAPSULE) != 42 || WEBHOOK.String() != "Webhook" {
		t.Errorf("WEBHOOK = %d (%q), want 43 (\"Webhook\")", int(WEBHOOK), WEBHOOK.String())
	}
}

// BL-333 (variant b): webhook::createSigned takes 455, unique among the operations
// named in this file, and its name round-trips through String.
func TestWebhookCreateSignedOp(t *testing.T) {
	if int(WHK_CreateSigned) != 455 {
		t.Errorf("WHK_CreateSigned = %d, want 455", int(WHK_CreateSigned))
	}
	if WHK_CreateSigned.String() != "webhook::createSigned" {
		t.Errorf("StatementOp(455).String() = %q, want %q", WHK_CreateSigned.String(), "webhook::createSigned")
	}
	for _, other := range []StatementOp{WHK_Create, WHK_Run, WHK_Login, WHK_Logout, BrowserSetViewport, BrowserCaptureToFile} {
		if other == WHK_CreateSigned {
			t.Errorf("WHK_CreateSigned shares its value with %s", other.String())
		}
	}
	if int(WHK_Create) != 449 || WHK_Create.String() != "webhook::create" {
		t.Errorf("WHK_Create changed: %d %q", int(WHK_Create), WHK_Create.String())
	}
}

// QX-03: browserDrag takes 456, the next free number after webhook::createSigned
// (455), and its name round-trips through String.
func TestBrowserDragOp(t *testing.T) {
	if int(BrowserDrag) != 456 {
		t.Errorf("BrowserDrag = %d, want 456", int(BrowserDrag))
	}
	if BrowserDrag.String() != "browserDrag" {
		t.Errorf("StatementOp(456).String() = %q, want %q", BrowserDrag.String(), "browserDrag")
	}
	if int(WHK_CreateSigned) != 455 {
		t.Errorf("WHK_CreateSigned = %d, want 455", int(WHK_CreateSigned))
	}
}

// SHOTOPS: the viewport and the screenshot operation take the next free numbers
// after BL-333's webhook operations (449 to 452), never reused.
func TestScreenshotOps(t *testing.T) {
	for _, c := range []struct {
		op   StatementOp
		want int
		name string
	}{
		{BrowserSetViewport, 453, "browserSetViewport"},
		{BrowserCaptureToFile, 454, "browserCaptureToFile"},
	} {
		if int(c.op) != c.want {
			t.Errorf("%s = %d, want %d", c.name, int(c.op), c.want)
		}
		if c.op.String() != c.name {
			t.Errorf("StatementOp(%d).String() = %q, want %q", c.want, c.op.String(), c.name)
		}
	}
	if int(BrowserModifierClick) != 448 {
		t.Errorf("BrowserModifierClick = %d, want 448", int(BrowserModifierClick))
	}
}
