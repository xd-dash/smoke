package ghxdsecrets

import (
 "context"
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "net/http"
 "io"
 "net/http/httptest"
 "os/exec"

 "filippo.io/age"
 "github.com/xd-dash/smoke/secrets"
)

func TestNativeSOPSDeviceTokenPersistence(t *testing.T) {
 dir := t.TempDir()
 id, err := age.GenerateX25519Identity()
 if err != nil { t.Fatal(err) }
 key := filepath.Join(dir, "age-identity")
 if err := os.WriteFile(key, []byte(id.String()+"\n"), 0600); err != nil { t.Fatal(err) }
 t.Setenv("SOPS_AGE_KEY_FILE", key)
 output := filepath.Join(dir, "encrypted", "ghxd.enc.json")
 token := accessToken{AccessToken:"synthetic-access-do-not-log", RefreshToken:"synthetic-refresh-do-not-log"}
 if err := writeEncryptedToken(context.Background(), key, output, token); err != nil { t.Fatal(err) }
 body, err := os.ReadFile(output)
 if err != nil { t.Fatal(err) }
 for _, value := range []string{token.AccessToken, token.RefreshToken} {
  if strings.Contains(string(body), value) { t.Fatal("credential plaintext leaked into ciphertext") }
 }
 if !strings.Contains(string(body), "\"sops\"") { t.Fatal("not a SOPS document") }
 plaintext, err := secrets.DecryptJSON(body, key)
 if err != nil { t.Fatal(err) }
 var loaded accessToken
 if err := json.Unmarshal(plaintext, &loaded); err != nil { t.Fatal(err) }
 if loaded.AccessToken != token.AccessToken || loaded.RefreshToken != token.RefreshToken {
  t.Fatal("token roundtrip mismatch")
 }
 if err := writeEncryptedToken(context.Background(), key, output, token); err == nil {
  t.Fatal("overwrote an existing credential")
 }
}


func TestDeviceAuthToGitBackedSOPSStore(t *testing.T) {
 dir := t.TempDir()
 id, err := age.GenerateX25519Identity()
 if err != nil { t.Fatal(err) }
 key := filepath.Join(dir, "age-identity")
 if err := os.WriteFile(key, []byte(id.String()+"\n"), 0600); err != nil { t.Fatal(err) }
 repo := filepath.Join(dir, "secrets-repo")
 if err := os.MkdirAll(repo, 0700); err != nil { t.Fatal(err) }
 if out, err := exec.Command("git", "-C", repo, "init").CombinedOutput(); err != nil {
  t.Fatalf("git init: %v: %s", err, out)
 }
 output := filepath.Join(repo, "github", "huram-abi.sops.json")
 access := "synthetic-device-access-token"
 refresh := "synthetic-device-refresh-token"
 polls := 0
 server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  if r.URL.Path == "/device/code" {
   if err := r.ParseForm(); err != nil { t.Fatal(err) }
   if r.Form.Get("client_id") != "Iv1.synthetic-client" {
    http.Error(w, "wrong client id", http.StatusBadRequest)
    return
   }
   w.Header().Set("Content-Type", "application/json")
   _, _ = w.Write([]byte(`{"device_code":"device-code","user_code":"ABCD-EFGH","verification_uri":"https://github.test/device","expires_in":30,"interval":0}`))
   return
  }
  if r.URL.Path == "/login/oauth/access_token" {
   polls++
   if polls == 1 {
    w.Header().Set("Content-Type", "application/json")
    _, _ = w.Write([]byte(`{"error":"authorization_pending"}`))
    return
   }
   w.Header().Set("Content-Type", "application/json")
   _, _ = w.Write([]byte(`{"access_token":"` + access + `","refresh_token":"` + refresh + `","token_type":"bearer","scope":"repo","expires_in":3600}`))
   return
  }
  http.NotFound(w, r)
 }))
 defer server.Close()
 oldDevice, oldToken, oldClient := deviceCodeEndpoint, accessTokenEndpoint, githubClient
 t.Cleanup(func() {
  deviceCodeEndpoint, accessTokenEndpoint, githubClient = oldDevice, oldToken, oldClient
 })
 deviceCodeEndpoint = server.URL + "/device/code"
 accessTokenEndpoint = server.URL + "/login/oauth/access_token"
 githubClient = server.Client()
 t.Setenv("GITHUB_CLIENT_ID", "Iv1.synthetic-client")
 t.Setenv("SOPS_AGE_KEY_FILE", key)
 t.Setenv("GHXD_SOPS_FILE", output)

 originalStdout := os.Stdout
 reader, writer, err := os.Pipe()
 if err != nil { t.Fatal(err) }
 os.Stdout = writer
 err = bootstrapGitHubToken(context.Background())
 _ = writer.Close()
 os.Stdout = originalStdout
 if err != nil { t.Fatal(err) }
 logBytes, err := io.ReadAll(reader)
 _ = reader.Close()
 if err != nil { t.Fatal(err) }
 logs := string(logBytes)
 for _, secret := range []string{access, refresh} {
  if strings.Contains(logs, secret) {
   t.Fatalf("device-auth logs contain token plaintext: %q", secret)
  }
 }
 body, err := os.ReadFile(output)
 if err != nil { t.Fatal(err) }
 for _, secret := range []string{access, refresh} {
  if strings.Contains(string(body), secret) {
   t.Fatalf("SOPS ciphertext contains token plaintext: %q", secret)
  }
 }
 plaintext, err := secrets.DecryptJSON(body, key)
 if err != nil { t.Fatal(err) }
 var saved accessToken
 if err := json.Unmarshal(plaintext, &saved); err != nil { t.Fatal(err) }
 if saved.AccessToken != access || saved.RefreshToken != refresh {
  t.Fatalf("saved token pair = %#v", saved)
 }
 if out, err := exec.Command("git", "-C", repo, "add", ".").CombinedOutput(); err != nil {
  t.Fatalf("git add: %v: %s", err, out)
 }
 staged, err := exec.Command("git", "-C", repo, "diff", "--cached", "--binary").CombinedOutput()
 if err != nil { t.Fatal(err) }
 for _, secret := range []string{access, refresh} {
  if strings.Contains(string(staged), secret) {
   t.Fatalf("Git-tracked output contains token plaintext: %q", secret)
  }
 }
}


func TestDeviceAuthorizationTimeoutHasFiveMinuteFloor(t *testing.T) {
 if got := deviceAuthorizationTimeout(120); got != 5*time.Minute {
  t.Fatalf("timeout for 120 seconds = %s, want 5m", got)
 }
 if got := deviceAuthorizationTimeout(900); got != 15*time.Minute {
  t.Fatalf("timeout for 900 seconds = %s, want 15m", got)
 }
}
