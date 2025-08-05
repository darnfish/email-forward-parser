package emailforwardparser

import (
	"fmt"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	regexp "github.com/wasilibs/go-re2"
)

type ExpectedEmailData struct {
	Subject string
	Body    string
	Message string
	From    struct {
		Name    string
		Address string
	}
	To []struct {
		Name    string
		Address string
	}
	CC []struct {
		Name    string
		Address string
	}
}

var expectedEmail = ExpectedEmailData{
	Subject: "Integer consequat non purus",
	Body:    "Aenean quis diam urna. Maecenas eleifend vulputate ligula ac consequat. Pellentesque cursus tincidunt mauris non venenatis.\nSed nec facilisis tellus. Nunc eget eros quis ex congue iaculis nec quis massa. Morbi in nisi tincidunt, euismod ante eget, eleifend nisi.\n\nPraesent ac ligula orci. Pellentesque convallis suscipit mi, at congue massa sagittis eget.",
	Message: "Praesent suscipit egestas hendrerit.\n\nAliquam eget dui dui.",
	From: struct {
		Name    string
		Address string
	}{
		Name:    "John Doe",
		Address: "john.doe@acme.com",
	},
	To: []struct {
		Name    string
		Address string
	}{
		{Name: "Bessie Berry", Address: "bessie.berry@acme.com"},
		{Name: "Suzanne", Address: "suzanne@globex.corp"},
	},
	CC: []struct {
		Name    string
		Address string
	}{
		{Name: "Walter Sheltan", Address: "walter.sheltan@acme.com"},
		{Name: "Nicholas", Address: "nicholas@globex.corp"},
	},
}

func readTestFiles(emailFile string, subjectFile string) (string, string) {
	var email string
	var subject string

	emailBytes, err := os.ReadFile("./fixtures/" + emailFile + ".txt")
	if err != nil {
		log.Fatal(err)
	}

	email = string(emailBytes)

	if len(subjectFile) > 0 {
		subjectBytes, err := os.ReadFile("./fixtures/" + subjectFile + ".txt")
		if err != nil {
			log.Fatal(err)
		}

		subject = string(subjectBytes)
	}

	return email, subject
}

func readAndParse(emailFile string, subjectFile string) ReadResult {
	email, subject := readTestFiles(emailFile, subjectFile)

	return Read(email, subject)
}


func testEmail(t *testing.T, result ReadResult, entryName string, skipFrom bool, skipTo bool, skipCc bool, skipMessage bool, skipBody bool) {
	assert.True(t, result.Forwarded, "%s: email should be detected as forwarded", entryName)
	assert.Equal(t, expectedEmail.Subject, result.Email.Subject, "%s: subject mismatch", entryName)
	if !skipBody {
		assert.Equal(t, expectedEmail.Body, result.Email.Body, "%s: body mismatch", entryName)
	}
	assert.Greater(t, len(result.Email.Date), 1, "%s: email date should not be empty", entryName)
	if !skipFrom {
		assert.Equal(t, expectedEmail.From.Name, result.Email.From.Name, "%s: from name mismatch", entryName)
		assert.Equal(t, expectedEmail.From.Address, result.Email.From.Address, "%s: from address mismatch", entryName)
	}
	if !skipTo {
		assert.NotEmpty(t, result.Email.To, "%s: To recipients should not be empty", entryName)
		if len(result.Email.To) > 0 {
			assert.Empty(t, result.Email.To[0].Name, "%s: first To recipient name should be empty", entryName)
			assert.Equal(t, expectedEmail.To[0].Address, result.Email.To[0].Address, "%s: first To recipient address mismatch", entryName)
		}
	}
	if !skipCc {
		assert.NotEmpty(t, result.Email.CC, "%s: CC recipients should not be empty", entryName)
		if len(result.Email.CC) >= 2 {
			assert.Equal(t, expectedEmail.CC[0].Name, result.Email.CC[0].Name, "%s: first CC recipient name mismatch", entryName)
			assert.Equal(t, expectedEmail.CC[0].Address, result.Email.CC[0].Address, "%s: first CC recipient address mismatch", entryName)
			assert.Equal(t, expectedEmail.CC[1].Name, result.Email.CC[1].Name, "%s: second CC recipient name mismatch", entryName)
			assert.Equal(t, expectedEmail.CC[1].Address, result.Email.CC[1].Address, "%s: second CC recipient address mismatch", entryName)
		}
	}
	if !skipMessage {
		assert.Equal(t, expectedEmail.Message, result.Message, "%s: message mismatch", entryName)
	}
}

type TestCase struct {
	Name        string
	EmailFile   string
	SubjectFile string
	SkipFrom    bool
	SkipTo      bool
	SkipCc      bool
	SkipMessage bool
	SkipBody    bool
	CustomTest  func(*testing.T, ReadResult, string)
}

func TestCommon(t *testing.T) {
	testCases := []TestCase{
		// Apple Mail tests
		{EmailFile: "apple_mail_cs_body"},
		{EmailFile: "apple_mail_da_body"},
		{EmailFile: "apple_mail_de_body"},
		{EmailFile: "apple_mail_en_body"},
		{EmailFile: "apple_mail_es_body"},
		{EmailFile: "apple_mail_fi_body"},
		{EmailFile: "apple_mail_fr_body"},
		{EmailFile: "apple_mail_hr_body"},
		{EmailFile: "apple_mail_hu_body"},
		{EmailFile: "apple_mail_it_body"},
		{EmailFile: "apple_mail_nl_body"},
		{EmailFile: "apple_mail_no_body"},
		{EmailFile: "apple_mail_pl_body"},
		{EmailFile: "apple_mail_pt_br_body"},
		{EmailFile: "apple_mail_pt_body"},
		{EmailFile: "apple_mail_ro_body"},
		{EmailFile: "apple_mail_ru_body"},
		{EmailFile: "apple_mail_sk_body"},
		{EmailFile: "apple_mail_sv_body"},
		{EmailFile: "apple_mail_tr_body"},
		{EmailFile: "apple_mail_uk_body"},

		// Gmail tests
		{EmailFile: "gmail_cs_body"},
		{EmailFile: "gmail_da_body"},
		{EmailFile: "gmail_de_body"},
		{EmailFile: "gmail_en_body"},
		{EmailFile: "gmail_es_body"},
		{EmailFile: "gmail_et_body"},
		{EmailFile: "gmail_fi_body"},
		{EmailFile: "gmail_fr_body"},
		{EmailFile: "gmail_hr_body"},
		{EmailFile: "gmail_hu_body"},
		{EmailFile: "gmail_it_body"},
		{EmailFile: "gmail_nl_body"},
		{EmailFile: "gmail_no_body"},
		{EmailFile: "gmail_pl_body"},
		{EmailFile: "gmail_pt_br_body"},
		{EmailFile: "gmail_pt_body"},
		{EmailFile: "gmail_ro_body"},
		{EmailFile: "gmail_ru_body"},
		{EmailFile: "gmail_sk_body"},
		{EmailFile: "gmail_sv_body"},
		{EmailFile: "gmail_tr_body"},
		{EmailFile: "gmail_uk_body"},

		// HubSpot tests
		{EmailFile: "hubspot_de_body"},
		{EmailFile: "hubspot_en_body"},
		{EmailFile: "hubspot_es_body"},
		{EmailFile: "hubspot_fi_body"},
		{EmailFile: "hubspot_fr_body"},
		{EmailFile: "hubspot_it_body"},
		{EmailFile: "hubspot_ja_body"},
		{EmailFile: "hubspot_nl_body"},
		{EmailFile: "hubspot_pl_body"},
		{EmailFile: "hubspot_pt_br_body"},
		{EmailFile: "hubspot_sv_body"},

		// Ionos tests
		{EmailFile: "ionos_one_and_one_en_body", SkipCc: true},

		// Missive tests
		{EmailFile: "missive_en_body"},

		// Outlook Live tests
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_cs_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_da_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_de_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_en_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_es_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_fr_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_hr_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_hu_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_it_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_nl_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_no_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_pl_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_pt_br_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_pt_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_ro_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_sk_subject"},
		{EmailFile: "outlook_live_body", SubjectFile: "outlook_live_sv_subject"},

		// Outlook 2013 tests
		{EmailFile: "outlook_2013_en_body", SubjectFile: "outlook_2013_en_subject"},

		// New Outlook 2019 tests
		{EmailFile: "new_outlook_2019_cs_body", SubjectFile: "new_outlook_2019_cs_subject"},
		{EmailFile: "new_outlook_2019_da_body", SubjectFile: "new_outlook_2019_da_subject"},
		{EmailFile: "new_outlook_2019_de_body", SubjectFile: "new_outlook_2019_de_subject"},
		{EmailFile: "new_outlook_2019_en_body", SubjectFile: "new_outlook_2019_en_subject"},
		{EmailFile: "new_outlook_2019_es_body", SubjectFile: "new_outlook_2019_es_subject"},
		{EmailFile: "new_outlook_2019_fi_body", SubjectFile: "new_outlook_2019_fi_subject"},
		{EmailFile: "new_outlook_2019_fr_body", SubjectFile: "new_outlook_2019_fr_subject"},
		{EmailFile: "new_outlook_2019_hu_body", SubjectFile: "new_outlook_2019_hu_subject"},
		{EmailFile: "new_outlook_2019_it_body", SubjectFile: "new_outlook_2019_it_subject"},
		{EmailFile: "new_outlook_2019_nl_body", SubjectFile: "new_outlook_2019_nl_subject"},
		{EmailFile: "new_outlook_2019_no_body", SubjectFile: "new_outlook_2019_no_subject"},
		{EmailFile: "new_outlook_2019_pl_body", SubjectFile: "new_outlook_2019_pl_subject"},
		{EmailFile: "new_outlook_2019_pt_br_body", SubjectFile: "new_outlook_2019_pt_br_subject"},
		{EmailFile: "new_outlook_2019_pt_body", SubjectFile: "new_outlook_2019_pt_subject"},
		{EmailFile: "new_outlook_2019_ru_body", SubjectFile: "new_outlook_2019_ru_subject"},
		{EmailFile: "new_outlook_2019_sk_body", SubjectFile: "new_outlook_2019_sk_subject"},
		{EmailFile: "new_outlook_2019_sv_body", SubjectFile: "new_outlook_2019_sv_subject"},
		{EmailFile: "new_outlook_2019_tr_body", SubjectFile: "new_outlook_2019_tr_subject"},

		// Outlook 2019 tests
		{EmailFile: "outlook_2019_cz_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_da_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_de_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_en_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_es_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_fi_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_fr_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_hu_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_it_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_nl_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_no_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_pl_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_pt_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_ru_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_sk_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_sv_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "outlook_2019_tr_body", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},

		// Thunderbird tests
		{EmailFile: "thunderbird_cs_body"},
		{EmailFile: "thunderbird_da_body"},
		{EmailFile: "thunderbird_de_body"},
		{EmailFile: "thunderbird_en_body"},
		{EmailFile: "thunderbird_es_body"},
		{EmailFile: "thunderbird_fi_body"},
		{EmailFile: "thunderbird_fr_body"},
		{EmailFile: "thunderbird_hr_body"},
		{EmailFile: "thunderbird_hu_body"},
		{EmailFile: "thunderbird_it_body"},
		{EmailFile: "thunderbird_nl_body"},
		{EmailFile: "thunderbird_no_body"},
		{EmailFile: "thunderbird_pl_body"},
		{EmailFile: "thunderbird_pt_br_body"},
		{EmailFile: "thunderbird_pt_body"},
		{EmailFile: "thunderbird_ro_body"},
		{EmailFile: "thunderbird_ru_body"},
		{EmailFile: "thunderbird_sk_body"},
		{EmailFile: "thunderbird_sv_body"},
		{EmailFile: "thunderbird_tr_body"},
		{EmailFile: "thunderbird_uk_body"},

		// Yahoo tests
		{EmailFile: "yahoo_cs_body"},
		{EmailFile: "yahoo_da_body"},
		{EmailFile: "yahoo_de_body"},
		{EmailFile: "yahoo_en_body"},
		{EmailFile: "yahoo_es_body"},
		{EmailFile: "yahoo_fi_body"},
		{EmailFile: "yahoo_fr_body"},
		{EmailFile: "yahoo_hu_body"},
		{EmailFile: "yahoo_it_body"},
		{EmailFile: "yahoo_nl_body"},
		{EmailFile: "yahoo_no_body"},
		{EmailFile: "yahoo_pl_body"},
		{EmailFile: "yahoo_pt_body"},
		{EmailFile: "yahoo_pt_br_body"},
		{EmailFile: "yahoo_ro_body"},
		{EmailFile: "yahoo_ru_body"},
		{EmailFile: "yahoo_sk_body"},
		{EmailFile: "yahoo_sv_body"},
		{EmailFile: "yahoo_tr_body"},
		{EmailFile: "yahoo_uk_body"},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, true, tc.SkipBody)

			assert.Empty(t, result.Message, "result.Message should be empty")

			if tc.CustomTest != nil {
				tc.CustomTest(t, result, tc.EmailFile)
			}
		})
	}
}

func TestAlternative1(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "apple_mail_en_body_variant_1", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "gmail_en_body_variant_1", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "hubspot_en_body_variant_1", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "missive_en_body_variant_1", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "outlook_live_en_body_variant_1", SubjectFile: "outlook_live_en_subject", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "new_outlook_2019_en_body_variant_1", SubjectFile: "new_outlook_2019_en_subject", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "yahoo_en_body_variant_1", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "thunderbird_en_body_variant_1", SkipTo: true, SkipCc: true, SkipMessage: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			assert.Empty(t, result.Email.To[0].Name, "First To recipient should have empty name")
			assert.Equal(t, expectedEmail.To[0].Address, result.Email.To[0].Address, "First To recipient address mismatch")
			assert.Empty(t, result.Email.To[1].Name, "Second To recipient should have empty name")
			assert.Equal(t, expectedEmail.To[1].Address, result.Email.To[1].Address, "Second To recipient address mismatch")
			assert.Empty(t, result.Email.CC, "CC should be empty")
		})
	}
}

func TestAlternative2(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "apple_mail_en_body_variant_2", SkipTo: true},
		{EmailFile: "gmail_en_body_variant_2", SkipTo: true},
		{EmailFile: "hubspot_en_body_variant_2", SkipTo: true},
		{EmailFile: "ionos_one_and_one_en_body_variant_2", SkipTo: true, SkipCc: true},
		{EmailFile: "missive_en_body_variant_2", SkipTo: true},
		{EmailFile: "outlook_live_en_body_variant_2", SubjectFile: "outlook_live_en_subject", SkipTo: true},
		{EmailFile: "new_outlook_2019_en_body_variant_2", SubjectFile: "new_outlook_2019_en_subject", SkipTo: true},
		{EmailFile: "outlook_2019_en_body_variant_2", SubjectFile: "outlook_2019_subject", SkipTo: true, SkipCc: true},
		{EmailFile: "yahoo_en_body_variant_2", SkipTo: true},
		{EmailFile: "thunderbird_en_body_variant_2", SkipTo: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			switch tc.EmailFile {
			case "outlook_2019_en_body_variant_2":
				// Skip To address validation for this specific case
			default:
				assert.Equal(t, expectedEmail.To[0].Address, result.Email.To[0].Address, "First To recipient address mismatch")
				assert.Equal(t, expectedEmail.To[1].Address, result.Email.To[1].Address, "Second To recipient address mismatch")
			}
		})
	}
}

// test different forms of from to cc
func TestAlternative3(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "apple_mail_en_body_variant_3", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "gmail_en_body_variant_3", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "missive_en_body_variant_3", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "outlook_live_en_body_variant_3", SubjectFile: "outlook_live_en_subject", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "new_outlook_2019_en_body_variant_3", SubjectFile: "new_outlook_2019_en_subject", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "yahoo_en_body_variant_3", SkipTo: true, SkipCc: true, SkipMessage: true},
		{EmailFile: "thunderbird_en_body_variant_3", SkipTo: true, SkipCc: true, SkipMessage: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			assert.Equal(t, expectedEmail.To[0].Name, result.Email.To[0].Name, "First To recipient name mismatch")
			assert.Equal(t, expectedEmail.To[0].Address, result.Email.To[0].Address, "First To recipient address mismatch")
			assert.Empty(t, result.Email.To[1].Name, "Second To recipient name should be empty")
			assert.Equal(t, expectedEmail.To[1].Address, result.Email.To[1].Address, "Second To recipient address mismatch")
			assert.Empty(t, result.Email.CC[0].Name, "First CC recipient name should be empty")
			assert.Equal(t, expectedEmail.CC[0].Address, result.Email.CC[0].Address, "First CC recipient address mismatch")
			assert.Equal(t, expectedEmail.CC[1].Name, result.Email.CC[1].Name, "Second CC recipient name mismatch")
			assert.Equal(t, expectedEmail.CC[1].Address, result.Email.CC[1].Address, "Second CC recipient address mismatch")
		})
	}
}


// Test not forwarded mails
func TestAlternative4(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "apple_mail_en_body_variant_4"},
		{EmailFile: "gmail_en_body_variant_4"},
		{EmailFile: "hubspot_en_body_variant_4"},
		{EmailFile: "missive_en_body_variant_4"},
		{EmailFile: "outlook_live_en_body_variant_4", SubjectFile: "outlook_live_en_subject_variant_4"},
		{EmailFile: "new_outlook_2019_en_body_variant_4", SubjectFile: "new_outlook_2019_en_subject_variant_4"},
		{EmailFile: "outlook_2019_en_body_variant_4", SubjectFile: "outlook_2019_en_subject_variant_4"},
		{EmailFile: "yahoo_en_body_variant_4"},
		{EmailFile: "thunderbird_en_body_variant_4"},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			assert.False(t, result.Forwarded, "Email should not be detected as forwarded")
		})
	}
}

func TestAlternative5(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "apple_mail_en_body_variant_5", SkipFrom: true, SkipMessage: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			assert.Empty(t, result.Email.From.Name, "From name should be empty")
			assert.Equal(t, expectedEmail.From.Address, result.Email.From.Address, "From address mismatch")
		})
	}
}

func TestAlternative6(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "apple_mail_en_body_variant_6", SkipCc: true, SkipMessage: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)
		})
	}
}

// TestAlternative7 tests Apple Mail variant 7 which handles comma-separated names in To recipients
// while keeping CC recipients with empty names. This tests mixed name formatting where some
// recipients have comma-formatted names ("Bessie, Berry") and others use standard format ("Suzanne").
func TestAlternative7(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "apple_mail_en_body_variant_7", SkipTo: true, SkipCc: true, SkipMessage: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			assert.Equal(t, "Bessie, Berry", result.Email.To[0].Name, "First To recipient should have comma-separated name")
			assert.Equal(t, expectedEmail.To[0].Address, result.Email.To[0].Address, "First To recipient address mismatch")
			assert.Equal(t, expectedEmail.To[1].Name, result.Email.To[1].Name, "Second To recipient name mismatch")
			assert.Equal(t, expectedEmail.To[1].Address, result.Email.To[1].Address, "Second To recipient address mismatch")
			assert.Empty(t, result.Email.CC[0].Name, "First CC recipient name should be empty")
			assert.Equal(t, expectedEmail.CC[0].Address, result.Email.CC[0].Address, "First CC recipient address mismatch")
			assert.Empty(t, result.Email.CC[1].Name, "Second CC recipient name should be empty")
			assert.Equal(t, expectedEmail.CC[1].Address, result.Email.CC[1].Address, "Second CC recipient address mismatch")
		})
	}
}

// TestAlternative8 tests Outlook Live variant 8 which has custom body parsing logic.
// This test validates that the email body is correctly extracted by splitting on the Subject line
// and trimming the result. It skips the standard body validation in testEmail and performs
// custom body extraction and comparison instead.
func TestAlternative8(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "outlook_live_en_body_variant_8", SkipBody: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			// Custom body parsing logic for this variant
			email, _ := readTestFiles(tc.EmailFile, "")
			separator := fmt.Sprintf("Subject: %s\n", expectedEmail.Subject)
			body := trimString(strings.Split(email, separator)[1])

			assert.Equal(t, body, result.Email.Body, "Custom parsed body should match extracted body")
		})
	}
}

  // Test: variant 9 (multiple From)
 // Test: variant 10 (no separator and different forms of labels)
func TestAlternative9(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "outlook_live_en_body_variant_9"},
		{EmailFile: "outlook_live_en_body_variant_10", SubjectFile: "outlook_live_en_subject_variant_10"},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)
		})
	}
}

// This test case validates comma-separated names like "John, Doe" and "Bessie, Berry" which appear to be a specific email
//    formatting variant. The refactored version is now consistent with the other table-driven tests and uses clear
//   assertion messages.
func TestAlternative11(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "outlook_live_en_body_variant_11", SkipFrom: true, SkipTo: true, SkipCc: true, SkipMessage: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			assert.Equal(t, "John, Doe", result.Email.From.Name, "From name should be 'John, Doe'")
			assert.Equal(t, expectedEmail.From.Address, result.Email.From.Address, "From address mismatch")
			assert.Equal(t, "Bessie, Berry", result.Email.To[0].Name, "First To recipient name should be 'Bessie, Berry'")
			assert.Equal(t, expectedEmail.To[0].Address, result.Email.To[0].Address, "First To recipient address mismatch")
			assert.Empty(t, result.Email.To[1].Name, "Second To recipient name should be empty")
			assert.Equal(t, expectedEmail.To[1].Address, result.Email.To[1].Address, "Second To recipient address mismatch")
			assert.Equal(t, "Walter, Sheltan", result.Email.CC[0].Name, "First CC recipient name should be 'Walter, Sheltan'")
			assert.Equal(t, expectedEmail.CC[0].Address, result.Email.CC[0].Address, "First CC recipient address mismatch")
			assert.Equal(t, "Nicholas, Landers", result.Email.CC[1].Name, "Second CC recipient name should be 'Nicholas, Landers'")
			assert.Equal(t, expectedEmail.CC[1].Address, result.Email.CC[1].Address, "Second CC recipient address mismatch")
		})
	}
}

// This test case validates an "unknown" email client variant where both the From address and first To address are
//  expected to be empty, which appears to be testing a specific edge case in email parsing.
func TestAlternative12(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "unknown_en_body_variant_12", SubjectFile: "unknown_en_subject", SkipFrom: true, SkipTo: true, SkipCc: true, SkipMessage: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			assert.Equal(t, expectedEmail.From.Name, result.Email.From.Name, "From name mismatch")
			assert.Empty(t, result.Email.From.Address, "From address should be empty")
			assert.Equal(t, expectedEmail.To[0].Name, result.Email.To[0].Name, "First To recipient name mismatch")
			assert.Empty(t, result.Email.To[0].Address, "First To recipient address should be empty")
		})
	}
}

// TestAlternative13 tests Apple Mail variant 13 which handles quoted email content with ">" prefixes.
// This test validates complex body parsing that removes email quote markers (lines starting with ">")
// and ensures the parsed body starts with the expected content. It performs two regex operations:
// 1. Removes lines that are only ">" characters with optional whitespace
// 2. Removes ">" prefixes from the beginning of lines
// This handles emails that contain quoted/forwarded content with standard email quoting conventions.
func TestAlternative13(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "apple_mail_en_body_variant_13", SkipBody: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			// Custom body parsing logic for quoted content
			email, _ := readTestFiles(tc.EmailFile, "")
			separator := fmt.Sprintf("Subject: %s\n", expectedEmail.Subject)
			body := strings.Split(email, separator)[1]

			// Remove email quote markers
			body = regexp.MustCompile(`(?m)^(>+)\s?$`).ReplaceAllString(body, "")       // Remove lines with only ">"
			body = regexp.MustCompile(`(?m)^(>+)\s?`).ReplaceAllString(body, "")        // Remove ">" prefixes
			body = preprocessString(body) // Trim and normalize whitespace

			assert.Equal(t, body, result.Email.Body, "Custom parsed body with quote removal should match extracted body")
			assert.True(t, strings.HasPrefix(result.Email.Body, expectedEmail.Body), "Parsed body should start with expected content")
		})
	}
}

// TestAlternative14 tests multiple email clients (Gmail, Outlook Live, New Outlook 2019, Thunderbird)
// variant 14 which uses different separators for body extraction. Most clients use Subject as separator,
// but Thunderbird uses CC line as separator. This tests the parser's ability to handle different
// email header formats and extract body content correctly based on client-specific separator patterns.
func TestAlternative14(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "gmail_en_body_variant_14", SkipBody: true},
		{EmailFile: "outlook_live_en_body_variant_14", SubjectFile: "outlook_live_en_subject", SkipBody: true},
		{EmailFile: "new_outlook_2019_en_body_variant_14", SubjectFile: "new_outlook_2019_fr_subject", SkipBody: true},
		{EmailFile: "new_outlook_2019_en_body_variant_14_1", SubjectFile: "new_outlook_2019_fr_subject", SkipBody: true},
		{EmailFile: "thunderbird_en_body_variant_14", SkipBody: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			// Custom body parsing with client-specific separators
			email, _ := readTestFiles(tc.EmailFile, "")
			separator := fmt.Sprintf("Subject: %s\n", expectedEmail.Subject)

			// Thunderbird uses CC line as separator instead of Subject
			if tc.EmailFile == "thunderbird_en_body_variant_14" {
				separator = fmt.Sprintf("CC: 	%s <%s>, %s <%s>\n", expectedEmail.CC[0].Name, expectedEmail.CC[0].Address, expectedEmail.CC[1].Name, expectedEmail.CC[1].Address)
			}

			body := strings.Split(email, separator)[1]
			body = preprocessString(body) // Trim and normalize whitespace

			assert.Equal(t, body, result.Email.Body, "Custom parsed body should match extracted body for %s", tc.EmailFile)
		})
	}
}

// TestAlternative15 tests variant 15 across multiple email clients (Gmail, Outlook Live, New Outlook 2019, Thunderbird)
// with similar client-specific separator logic as TestAlternative14. This appears to be another variation
// of the same separator pattern testing - most clients use Subject as separator, but Thunderbird uses CC line.
// This tests consistency across different email format variations while maintaining client-specific parsing rules.
func TestAlternative15(t *testing.T) {
	testCases := []TestCase{
		{EmailFile: "gmail_en_body_variant_15", SkipBody: true},
		{EmailFile: "outlook_live_en_body_variant_15", SubjectFile: "outlook_live_en_subject", SkipBody: true},
		{EmailFile: "new_outlook_2019_en_body_variant_15", SubjectFile: "new_outlook_2019_fr_subject", SkipBody: true},
		{EmailFile: "thunderbird_en_body_variant_15", SkipBody: true},
	}

	for _, tc := range testCases {
		t.Run(tc.EmailFile, func(t *testing.T) {
			result := readAndParse(tc.EmailFile, tc.SubjectFile)
			testEmail(t, result, tc.EmailFile, tc.SkipFrom, tc.SkipTo, tc.SkipCc, tc.SkipMessage, tc.SkipBody)

			// Custom body parsing with client-specific separators (same logic as TestAlternative14)
			email, _ := readTestFiles(tc.EmailFile, "")
			separator := fmt.Sprintf("Subject: %s\n", expectedEmail.Subject)

			// Thunderbird uses CC line as separator instead of Subject
			if tc.EmailFile == "thunderbird_en_body_variant_15" {
				separator = fmt.Sprintf("CC: 	%s <%s>, %s <%s>\n", expectedEmail.CC[0].Name, expectedEmail.CC[0].Address, expectedEmail.CC[1].Name, expectedEmail.CC[1].Address)
			}

			body := strings.Split(email, separator)[1]
			body = preprocessString(body) // Trim and normalize whitespace

			assert.Equal(t, body, result.Email.Body, "Custom parsed body should match extracted body for %s", tc.EmailFile)
		})
	}
}
