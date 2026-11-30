package main
import("net/http";"net/http/httptest";"testing")
func TestHealth(t *testing.T){r:=httptest.NewRecorder();handler().ServeHTTP(r,httptest.NewRequest(http.MethodGet,"/healthz",nil));if r.Code!=200||r.Body.Len()==0{t.Fatalf("health response: %d",r.Code)}}
func TestCapabilities(t *testing.T){r:=httptest.NewRecorder();handler().ServeHTTP(r,httptest.NewRequest(http.MethodGet,"/v1/capabilities",nil));if r.Code!=200||r.Body.Len()==0{t.Fatalf("capability response: %d",r.Code)}}
