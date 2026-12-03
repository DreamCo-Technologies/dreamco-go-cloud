package gateway

import (
 "bytes"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "testing"
)
func TestHealthAndReadiness(t *testing.T){h:=NewHandler(nil,"");w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(http.MethodGet,"/healthz",nil));if w.Code!=200{t.Fatalf("health: %d",w.Code)};w=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(http.MethodGet,"/readyz",nil));if w.Code!=503{t.Fatalf("ready: %d",w.Code)}}
func TestSignedTaskAcceptedButNotExecuted(t *testing.T){key:=[]byte("test-key");repo:="DreamCo-Technologies/dreamco-go-cloud";e:=Envelope{Schema:"dreamco.buddy_envelope.v1",TaskID:"task-1",TargetRepository:repo,Objective:"build a health endpoint",IssuedAt:"2026-12-03T00:00:00Z",Inputs:map[string]any{}};sig,err:=Sign(e,key);if err!=nil{t.Fatal(err)};e.Signature=sig;b,_:=json.Marshal(e);w:=httptest.NewRecorder();NewHandler(key,repo).ServeHTTP(w,httptest.NewRequest(http.MethodPost,"/api/v1/tasks",bytes.NewReader(b)));if w.Code!=202{t.Fatalf("status: %d body=%s",w.Code,w.Body.String())}}
func TestWrongSignatureRejected(t *testing.T){key:=[]byte("test-key");repo:="DreamCo-Technologies/dreamco-go-cloud";e:=Envelope{Schema:"dreamco.buddy_envelope.v1",TaskID:"task-1",TargetRepository:repo,Objective:"build",IssuedAt:"now",Inputs:map[string]any{},Signature:"00"};b,_:=json.Marshal(e);w:=httptest.NewRecorder();NewHandler(key,repo).ServeHTTP(w,httptest.NewRequest(http.MethodPost,"/api/v1/tasks",bytes.NewReader(b)));if w.Code!=401{t.Fatalf("status: %d",w.Code)}}
