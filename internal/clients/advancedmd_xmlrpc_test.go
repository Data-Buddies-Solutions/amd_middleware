package clients

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"advancedmd-token-management/internal/domain"
	"advancedmd-token-management/internal/safeerrors"
	"advancedmd-token-management/internal/session"
)

func xmlrpcTestNow() time.Time {
	return time.Date(2026, time.June, 1, 16, 0, 0, 0, time.UTC)
}

func newTestXMLRPCClient(t *testing.T, handler http.Handler) (*AdvancedMDClient, *session.TokenData, func()) {
	t.Helper()
	return newTestXMLRPCClientAt(t, handler, xmlrpcTestNow)
}

func newTestXMLRPCClientAt(t *testing.T, handler http.Handler, now func() time.Time) (*AdvancedMDClient, *session.TokenData, func()) {
	t.Helper()
	server := httptest.NewTLSServer(handler)

	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	xmlrpcURL := server.URL[8:]

	tokenData := &session.TokenData{
		Token:       "Bearer test-token",
		CookieToken: "token=test-token",
		XmlrpcURL:   xmlrpcURL,
	}

	return NewAdvancedMDClient(httpClient, now), tokenData, server.Close
}

func TestAdvancedMDClient_LookupPatientCandidates_SingleResult(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "token=test-token" {
			t.Errorf("Expected Cookie 'token=test-token', got %q", r.Header.Get("Cookie"))
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type 'application/json', got %q", r.Header.Get("Content-Type"))
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Results": {
					"patientlist": {
						"@itemcount": "1",
						"patient": {
							"@id": "pat123",
							"@name": "SMITH,JOHN",
							"@dob": "01/15/1980",
							"@gender": "M",
							"@chart": "12345",
							"contactinfo": {
								"@homephone": "555-123-4567"
							}
						}
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	read, err := client.LookupPatientCandidates(context.Background(), tokenData, "John", "01/15/1980")
	if err != nil {
		t.Fatalf("LookupPatientCandidates failed: %v", err)
	}
	patients := read.Patients

	if len(patients) != 1 {
		t.Fatalf("Expected 1 patient, got %d", len(patients))
	}

	p := patients[0]
	if p.ID != "123" {
		t.Errorf("Expected ID '123' (stripped), got %q", p.ID)
	}
	if p.FullName != "SMITH,JOHN" {
		t.Errorf("Expected FullName 'SMITH,JOHN', got %q", p.FullName)
	}
	if p.DOB != "01/15/1980" {
		t.Errorf("Expected DOB '01/15/1980', got %q", p.DOB)
	}
	if p.Phone != "555-123-4567" {
		t.Errorf("Expected Phone '555-123-4567', got %q", p.Phone)
	}
}

func TestAdvancedMDClient_AddPatient(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		patient := payload["ppmdmsg"].(map[string]interface{})["patientlist"].(map[string]interface{})["patient"].(map[string]interface{})
		if ssn, ok := patient["@ssn"]; !ok || ssn != "" {
			t.Fatalf("patient @ssn = %q (present %v), want empty attribute", ssn, ok)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
				"PPMDResults": {
				"Results": {
					"patientlist": {
						"patient": {
							"@id": "pat789",
							"@name": "DOE,JANE",
							"@respparty": "resp123"
						}
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	created, err := client.AddPatient(context.Background(), tokenData, domain.PatientCreate{
		FirstName: "Jane",
		LastName:  "Doe",
		DOB:       "03/20/1990",
		Phone:     "(555)123-4567",
		Email:     "jane@example.com",
		Street:    "123 Main St",
		City:      "Springfield",
		State:     "FL",
		Zip:       "33333",
		Sex:       "F",
	}, "620")
	if err != nil {
		t.Fatalf("AddPatient failed: %v", err)
	}

	if created != (domain.CreatedPatient{ID: "789", RespPartyID: "resp123", Name: "DOE,JANE"}) {
		t.Errorf("AddPatient() = %+v", created)
	}
}

func TestAdvancedMDClient_AddPatient_AMDError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Error": {"@message": "Duplicate patient detected"}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	_, err := client.AddPatient(context.Background(), tokenData, domain.PatientCreate{
		FirstName: "Jane",
		LastName:  "Doe",
		DOB:       "03/20/1990",
		Phone:     "(555)123-4567",
		Email:     "jane@example.com",
		Street:    "123 Main St",
		City:      "Springfield",
		State:     "FL",
		Zip:       "33333",
		Sex:       "F",
	}, "620")

	if err == nil {
		t.Fatal("Expected error for AMD error response, got nil")
	}
}

func TestAdvancedMDClient_AddPatientUnexpectedResponseOmitsProviderBody(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"PPMDResults": {"Results": {"note": "DOE,JANE 352-401-5555"}}}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	_, err := client.AddPatient(context.Background(), tokenData, domain.PatientCreate{
		FirstName: "Jane",
		LastName:  "Doe",
	}, "620")
	if err == nil {
		t.Fatal("Expected error for unexpected response, got nil")
	}
	if strings.Contains(err.Error(), "DOE") || strings.Contains(err.Error(), "401") {
		t.Fatalf("error retains provider body: %q", err.Error())
	}
	if got := safeerrors.Classify(err); got != safeerrors.CategoryInvalidResponse {
		t.Fatalf("Classify() = %q, want %q", got, safeerrors.CategoryInvalidResponse)
	}
}

func TestAdvancedMDClient_GetDemographic(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Results": {
					"patientlist": {
							"patient": {
								"@id": "pat123",
								"@name": "DOE,JANE",
								"@respparty": "resp456",
								"@dob": "08/18/2000",
							"insplanlist": {
								"insplan": {
									"@id": "ins789",
								"@carrier": "car40906",
								"@subscriber": "resp456",
								"@subscribernum": "H123",
								"@enddate": "",
									"@coverage": "1",
									"insnote": {"#text": "Humana Gold Plus HMO", "@insnotefid": "12252662"}
								}
							}
						}
					},
					"carrierlist": {
						"carrier": {
							"@id": "car40906",
							"@name": "HUMANA MEDICARE"
						}
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	result, err := client.GetDemographic(context.Background(), tokenData, "pat123")
	if err != nil {
		t.Fatalf("GetDemographic failed: %v", err)
	}
	if result.InsuranceNote != "Humana Gold Plus HMO" {
		t.Errorf("Expected insurance note 'Humana Gold Plus HMO', got %q", result.InsuranceNote)
	}

	if result.CarrierName != "HUMANA MEDICARE" {
		t.Errorf("Expected carrier name 'HUMANA MEDICARE', got %q", result.CarrierName)
	}
	if result.FullName != "DOE,JANE" {
		t.Errorf("Expected patient name 'DOE,JANE', got %q", result.FullName)
	}
	if result.CarrierID != "car40906" {
		t.Errorf("Expected carrier ID 'car40906', got %q", result.CarrierID)
	}
	if result.InsPlanID != "ins789" {
		t.Errorf("Expected insplan ID 'ins789', got %q", result.InsPlanID)
	}
	if result.RespPartyID != "resp456" {
		t.Errorf("Expected resp party ID 'resp456', got %q", result.RespPartyID)
	}
	if result.SubscriberNum != "H123" {
		t.Errorf("Expected subscriber number 'H123', got %q", result.SubscriberNum)
	}
	if !result.InsuranceStateKnown {
		t.Fatal("Expected complete insurance state")
	}
}

func TestAdvancedMDClient_GetDemographic_BadDebtStatus(t *testing.T) {
	for description, want := range map[string]bool{
		"BAD DEBT":   true,
		"BADDEBT":    true,
		" bad debt ": true,
		"":           false,
		"DECEASED":   false,
	} {
		t.Run(description, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"PPMDResults":{"Results":{"patientlist":{"patient":{
					"@id": "pat123", "@name": "DOE,JANE", "@dob": "08/18/2000",
					"@inactivestatus": "215", "@inactivedescription": %q,
					"insplanlist": ""}}}}}`, description)
			})
			client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
			defer cleanup()

			result, err := client.GetDemographic(context.Background(), tokenData, "pat123")
			if err != nil {
				t.Fatalf("GetDemographic failed: %v", err)
			}
			if result.BadDebt != want {
				t.Fatalf("BadDebt = %v, want %v", result.BadDebt, want)
			}
		})
	}
}

func TestAdvancedMDClient_GetDemographic_MalformedInsuranceStateIsIncomplete(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Results": {
					"patientlist": {
						"patient": {
							"@id": "pat123",
							"@respparty": "resp456",
							"insplanlist": {"insplan": "malformed"}
						}
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	result, err := client.GetDemographic(context.Background(), tokenData, "pat123")
	if err != nil {
		t.Fatalf("GetDemographic failed: %v", err)
	}
	if result.InsuranceStateKnown {
		t.Fatal("Malformed insurance state must not be usable for reconciliation")
	}
}

func TestAdvancedMDClient_GetDemographic_EmptyEnvelopeFails(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	if _, err := client.GetDemographic(context.Background(), tokenData, "pat123"); err == nil {
		t.Fatal("Empty demographic envelope must not be treated as authoritative")
	}
}

func TestAdvancedMDClient_GetDemographic_ProviderFaultFails(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"PPMDResults":{"Error":{"Fault":{"detail":{"description":"not found"}}}}}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	if _, err := client.GetDemographic(context.Background(), tokenData, "pat123"); err == nil {
		t.Fatal("Provider fault must not be treated as authoritative")
	}
}

func TestAdvancedMDClient_GetDemographic_MismatchedPatientFails(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Results": {
					"patientlist": {
						"patient": {
							"@id": "pat999",
							"@respparty": "resp999"
						}
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	if _, err := client.GetDemographic(context.Background(), tokenData, "pat123"); err == nil {
		t.Fatal("Demographics for another patient must not be authoritative")
	}
}

func TestAdvancedMDClient_GetDemographic_MultipleCarriers(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Results": {
					"patientlist": {
						"patient": {
							"@id": "pat123",
							"@respparty": "resp456",
							"insplanlist": {
								"insplan": {"@id": "ins100", "@carrier": "car40906", "@enddate": "", "@coverage": "1", "@subscriber": "resp456"}
							}
						}
					},
					"carrierlist": {
						"carrier": [
							{"@id": "car40887", "@name": "AETNA"},
							{"@id": "car40906", "@name": "HUMANA MEDICARE"}
						]
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	result, err := client.GetDemographic(context.Background(), tokenData, "pat123")
	if err != nil {
		t.Fatalf("GetDemographic failed: %v", err)
	}

	if result.CarrierName != "HUMANA MEDICARE" {
		t.Errorf("Expected carrier name 'HUMANA MEDICARE', got %q", result.CarrierName)
	}
	if result.CarrierID != "car40906" {
		t.Errorf("Expected carrier ID 'car40906', got %q", result.CarrierID)
	}
}

func TestAdvancedMDClient_GetDemographic_MultiplePlansPicksActive(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Results": {
					"patientlist": {
						"patient": {
							"@id": "pat123",
							"@respparty": "resp456",
							"insplanlist": {
								"insplan": [
									{"@id": "ins100", "@carrier": "car40887", "@enddate": "04/08/2026", "@coverage": "1", "@subscriber": "resp456"},
									{"@id": "ins200", "@carrier": "car40906", "@enddate": "", "@coverage": "1", "@subscriber": "resp456"}
								]
							}
						}
					},
					"carrierlist": {
						"carrier": [
							{"@id": "car40887", "@name": "AETNA"},
							{"@id": "car40906", "@name": "HUMANA MEDICARE"}
						]
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	result, err := client.GetDemographic(context.Background(), tokenData, "pat123")
	if err != nil {
		t.Fatalf("GetDemographic failed: %v", err)
	}

	if result.InsPlanID != "ins200" {
		t.Errorf("Expected active insplan ID 'ins200', got %q", result.InsPlanID)
	}
	if result.CarrierID != "car40906" {
		t.Errorf("Expected active carrier ID 'car40906', got %q", result.CarrierID)
	}
	if result.CarrierName != "HUMANA MEDICARE" {
		t.Errorf("Expected carrier name 'HUMANA MEDICARE', got %q", result.CarrierName)
	}
}

func TestAdvancedMDClient_GetDemographic_MultipleActivePrimaryPlansIsIncomplete(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Results": {
					"patientlist": {
						"patient": {
							"@id": "pat123",
							"@respparty": "resp456",
							"insplanlist": {
								"insplan": [
									{"@id": "ins100", "@carrier": "car40887", "@coverage": "1"},
									{"@id": "ins200", "@carrier": "car40906", "@coverage": "1"}
								]
							}
						}
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	result, err := client.GetDemographic(context.Background(), tokenData, "pat123")
	if err != nil {
		t.Fatalf("GetDemographic failed: %v", err)
	}
	if result.InsuranceStateKnown {
		t.Fatal("Multiple active primary plans must not be authoritative for reconciliation")
	}
}

func TestAdvancedMDClient_EndDateInsurance_EmptyErrorIsNotRejection(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"PPMDResults":{"Results":{"@success":"1"},"Error":{}}}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	if err := client.EndDateInsurance(context.Background(), tokenData, "pat123", "ins789"); err != nil {
		t.Fatalf("Empty Error object must not be explicit rejection: %v", err)
	}
}

func TestAdvancedMDClient_EndDateInsurance_SendsTheEasternCalendarDate(t *testing.T) {
	var sent struct {
		Message struct {
			MsgTime string `json:"@msgtime"`
			Patient struct {
				Plans struct {
					Plan struct {
						EndDate string `json:"@enddate"`
					} `json:"insplan"`
				} `json:"insplanlist"`
			} `json:"patient"`
		} `json:"ppmdmsg"`
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"PPMDResults":{"Results":{"@success":"1"}}}`))
	})
	evening := func() time.Time { return time.Date(2026, time.October, 21, 1, 30, 0, 0, time.UTC) }

	client, tokenData, cleanup := newTestXMLRPCClientAt(t, handler, evening)
	defer cleanup()

	if err := client.EndDateInsurance(context.Background(), tokenData, "pat123", "ins789"); err != nil {
		t.Fatalf("EndDateInsurance: %v", err)
	}
	if got := sent.Message.Patient.Plans.Plan.EndDate; got != "10/20/2026" {
		t.Fatalf("enddate = %q at 21:30 EDT on 10/20/2026, want the Eastern date 10/20/2026", got)
	}
	if got := sent.Message.MsgTime; got != "10/21/2026 01:30:00 AM" {
		t.Fatalf("msgtime = %q, want the unchanged UTC wall clock 10/21/2026 01:30:00 AM", got)
	}
}

func TestAdvancedMDClient_InsuranceWritesSendTheAddInsuranceEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name  string
		write func(context.Context, *AdvancedMDClient, *session.TokenData) error
		want  string
	}{
		{"add", func(ctx context.Context, c *AdvancedMDClient, token *session.TokenData) error {
			return c.AddInsurance(ctx, token, "pat123", "resp456", "car308175", "H123")
		}, `{"ppmdmsg":{"@action":"addinsurance","@class":"api","@msgtime":"06/01/2026 04:00:00 PM","patient":{"@changed":"1","@id":"pat123","insplanlist":{"insplan":{"@carrier":"car308175","@copay":"0.00","@coverage":"1","@hipaarelationship":"18","@id":"","@relationship":"1","@subscriber":"resp456","@subscribernum":"H123"}}}}}`},
		{"end-date", func(ctx context.Context, c *AdvancedMDClient, token *session.TokenData) error {
			return c.EndDateInsurance(ctx, token, "pat123", "ins789")
		}, `{"ppmdmsg":{"@action":"addinsurance","@class":"api","@msgtime":"06/01/2026 04:00:00 PM","patient":{"@changed":"1","@id":"pat123","insplanlist":{"insplan":{"@enddate":"06/01/2026","@id":"ins789"}}}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sent []byte
			client, tokenData, cleanup := newTestXMLRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				sent, _ = io.ReadAll(r.Body)
				w.Write([]byte(`{"PPMDResults":{"Results":{"@success":"1"}}}`))
			}))
			defer cleanup()

			if err := tc.write(context.Background(), client, tokenData); err != nil {
				t.Fatalf("write: %v", err)
			}
			if string(sent) != tc.want {
				t.Fatalf("request body =\n%s\nwant\n%s", sent, tc.want)
			}
		})
	}
}

func TestAdvancedMDClient_GetSchedulerSetup(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"PPMDResults": {
				"Results": {
					"columnlist": {
						"column": [
							{
								"@id": "col1513",
								"@name": "DR. BACH - BP",
								"@profile": "prof620",
								"@facility": "fac1568",
								"columnsetting": {
									"@start": "0800",
									"@end": "1700",
									"@interval": "15",
									"@maxapptsperslot": "0",
									"@workweek": "1111100"
								}
							}
						]
					},
					"profilelist": {
						"profile": [
							{"@id": "prof620", "@code": "ABCH", "@name": "BACH, AUSTIN"}
						]
					},
					"facilitylist": {
						"facility": [
							{"@id": "fac1568", "@code": "ABSPR", "@name": "ABITA EYE GROUP SPRING HILL"}
						]
					}
				}
			}
		}`))
	})

	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	setup, err := client.GetSchedulerSetup(context.Background(), tokenData)
	if err != nil {
		t.Fatalf("GetSchedulerSetup failed: %v", err)
	}

	if len(setup.Columns) != 1 {
		t.Fatalf("Expected 1 column, got %d", len(setup.Columns))
	}
	col := setup.Columns[0]
	if col.ID != 1513 {
		t.Errorf("Expected column ID '1513' (stripped), got %d", col.ID)
	}
	if col.ProfileID != 620 {
		t.Errorf("Expected profile ID '620' (stripped), got %d", col.ProfileID)
	}
	if col.FacilityID != 1568 {
		t.Errorf("Expected facility ID '1568' (stripped), got %d", col.FacilityID)
	}
	if col.StartTime != "08:00" {
		t.Errorf("Expected start time '08:00', got %q", col.StartTime)
	}
	if col.EndTime != "17:00" {
		t.Errorf("Expected end time '17:00', got %q", col.EndTime)
	}
	if col.Interval != 15 {
		t.Errorf("Expected interval 15, got %d", col.Interval)
	}
}

func TestConvertPatients_PrefersCellPhone(t *testing.T) {
	amdPatients := []amdPatient{
		{
			ID:   "pat100",
			Name: "DOE,JANE",
			DOB:  "03/20/1990",
			ContactInfo: amdContactInfo{
				HomePhone: "555-999-8888",
				CellPhone: "555-111-2222",
			},
		},
	}

	patients := convertPatients(amdPatients)

	if got := patients[0].Phone; got != "555-111-2222" {
		t.Errorf("Phone = %q, want cell phone", got)
	}
}

func TestLookupPatientCandidatesCompleteness(t *testing.T) {
	row := `{"@id":"pat1","@name":"MEYER,JANE","@dob":"01/01/1980"}`
	for _, tc := range []struct {
		name, metadata, rows string
		complete             bool
		wantError            bool
	}{
		{"single", `"@itemcount":"1","@page":"1","@pagecount":"1"`, row, true, false},
		{"middle names", `"@itemcount":"2","@page":"1","@pagecount":"1"`, `[{"@id":"pat1","@name":"MEYER,JANE ANN","@dob":"01/01/1980"},{"@id":"pat2","@name":"MEYER,JANE BETH","@dob":"01/01/1980"}]`, true, false},
		{"empty", `"@itemcount":"0","@page":"1","@pagecount":"0"`, `[]`, true, false},
		{"missing metadata", `"@itemcount":"1"`, row, false, false},
		{"more pages", `"@itemcount":"1","@page":"1","@pagecount":"2"`, row, false, true},
		{"count mismatch", `"@itemcount":"2","@page":"1","@pagecount":"1"`, row, false, true},
		{"contradictory empty", `"@itemcount":"0","@page":"1","@pagecount":"0"`, row, false, true},
		{"duplicate ID", `"@itemcount":"2","@page":"1","@pagecount":"1"`, `[` + row + `,` + row + `]`, false, true},
		{"missing DOB", `"@itemcount":"1","@page":"1","@pagecount":"1"`, `{"@id":"pat1","@name":"MEYER,JANE"}`, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client, token, cleanup := newTestXMLRPCClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				var request amdLookupRequest
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Fatal(err)
				}
				if request.PPMDMsg.Name != ",Jane" {
					t.Errorf("unexpected name query")
				}
				w.Write([]byte(`{"PPMDResults":{"Results":{"patientlist":{` + tc.metadata + `,"patient":` + tc.rows + `}}}}`))
			}))
			defer cleanup()
			read, err := client.LookupPatientCandidates(context.Background(), token, "Jane", "01/15/1980")
			if tc.wantError {
				if err == nil || read.Complete || len(read.Patients) != 0 {
					t.Fatal("malformed lookup must fail without partial candidates")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if read.Complete != tc.complete {
				t.Errorf("complete=%v want %v", read.Complete, tc.complete)
			}
			if tc.complete && len(read.Patients) > 0 && read.Patients[0].Name().Last != "MEYER" {
				t.Error("missing surname")
			}
			if tc.name == "middle names" && (len(read.Patients) != 2 || read.Patients[0].Name().First() != "JANE" || read.Patients[1].Name().First() != "JANE") {
				t.Fatal("first-and-middle parsing lost collision")
			}
			if calls != 1 {
				t.Errorf("requests=%d", calls)
			}
		})
	}
}

func TestAdvancedMDClient_GetDemographic_ActivePlanWithoutCarrierIsIncomplete(t *testing.T) {
	for name, plans := range map[string]string{
		"single": `{"@id": "ins1", "@coverage": "1"}`,
		"array":  `[{"@id": "ins1", "@coverage": "1"}, {"@id": "ins2", "@carrier": "car1", "@enddate": "01/01/2020"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Write([]byte(`{"PPMDResults": {"Results": {"patientlist": {"patient": {"@id": "pat123", "insplanlist": {"insplan": ` + plans + `}}}}}}`))
			})
			client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
			defer cleanup()

			result, err := client.GetDemographic(context.Background(), tokenData, "pat123")
			if err != nil || result.InsuranceStateKnown || result.CarrierID != "" {
				t.Fatalf("GetDemographic() = %+v, err = %v", result, err)
			}
		})
	}
}

func TestAdvancedMDClient_AddPatientAcceptsPatientArray(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"PPMDResults": {"Results": {"patientlist": {"patient": [{"@id": "pat789", "@name": "DOE,JANE", "@respparty": "resp123"}]}}}}`))
	})
	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	created, err := client.AddPatient(context.Background(), tokenData, domain.PatientCreate{FirstName: "Jane", LastName: "Doe"}, "620")
	if err != nil || created != (domain.CreatedPatient{ID: "789", RespPartyID: "resp123", Name: "DOE,JANE"}) {
		t.Fatalf("AddPatient() = %+v, err = %v", created, err)
	}
}

func TestAdvancedMDClient_GetSchedulerSetupAcceptsNumericAttributes(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"PPMDResults": {"Results": {"columnlist": {"column": {"@id": 1513, "@name": "BACH", "@profile": "prof620", "@facility": 1568,
			"columnsetting": {"@start": "08:00", "@end": "17:00", "@interval": 15, "@maxapptsperslot": "2", "@workweek": "1111100"}}}}}}`))
	})
	client, tokenData, cleanup := newTestXMLRPCClient(t, handler)
	defer cleanup()

	setup, err := client.GetSchedulerSetup(context.Background(), tokenData)
	if err != nil || len(setup.Columns) != 1 {
		t.Fatalf("GetSchedulerSetup() = %+v, err = %v", setup, err)
	}
	column := setup.Columns[0]
	if column.ID != 1513 || column.ProfileID != 620 || column.FacilityID != 1568 || column.Interval != 15 || column.StartTime != "08:00" || column.Workweek != 62 {
		t.Fatalf("column = %+v", column)
	}
}

func dropSecondRequestOnReusedConnection(t *testing.T, requests *atomic.Int32, response string) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, sent := r.Header["Idempotency-Key"]; sent {
			t.Errorf("Idempotency-Key reached AdvancedMD: %q", r.Header.Values("Idempotency-Key"))
		}
		if requests.Add(1) == 2 {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Errorf("Hijack: %v", err)
				return
			}
			conn.Close()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(response))
	})
}

func TestAdvancedMDClient_ReadRetriesOnceWhenReusedConnectionIsDead(t *testing.T) {
	var requests atomic.Int32
	client, tokenData, cleanup := newTestXMLRPCClient(t, dropSecondRequestOnReusedConnection(t, &requests,
		`{"PPMDResults":{"Results":{"patientlist":{"patient":{"@id":"pat123","@name":"DOE,JANE","@dob":"08/18/2000"}}}}}`))
	defer cleanup()

	for attempt := 1; attempt <= 2; attempt++ {
		if _, err := client.GetDemographic(context.Background(), tokenData, "pat123"); err != nil {
			t.Fatalf("GetDemographic attempt %d: %v", attempt, err)
		}
	}
	if got := requests.Load(); got != 3 {
		t.Fatalf("server requests = %d, want 3 with one resend of the dropped read", got)
	}
}

func TestAdvancedMDClient_WriteIsNotResentWhenReusedConnectionIsDead(t *testing.T) {
	var requests atomic.Int32
	client, tokenData, cleanup := newTestXMLRPCClient(t, dropSecondRequestOnReusedConnection(t, &requests,
		`{"PPMDResults":{"Results":{"@success":"1"},"Error":{}}}`))
	defer cleanup()

	if err := client.EndDateInsurance(context.Background(), tokenData, "pat123", "ins789"); err != nil {
		t.Fatalf("first EndDateInsurance: %v", err)
	}
	err := client.EndDateInsurance(context.Background(), tokenData, "pat123", "ins789")
	if safeerrors.Classify(err) != safeerrors.CategoryNetwork {
		t.Fatalf("second EndDateInsurance error = %v, want a network failure", err)
	}
	if got := requests.Load(); got != 2 {
		t.Fatalf("server requests = %d, want 2 with no resend of the write", got)
	}
}

func TestInsNoteTextReadsOnlyTheObservedShape(t *testing.T) {
	for _, test := range []struct {
		raw  string
		want string
	}{
		{`{"#text": "Simply Medicaid", "@insnotefid": "1"}`, "Simply Medicaid"},
		{`{"@insnotefid": "1"}`, ""},
		{`"Simply Medicaid"`, ""},
		{``, ""},
	} {
		var raw json.RawMessage
		if test.raw != "" {
			raw = json.RawMessage(test.raw)
		}
		if got := insNoteTextOrEmpty(raw); got != test.want {
			t.Errorf("insNoteTextOrEmpty(%s) = %q, want %q", test.raw, got, test.want)
		}
	}
}
