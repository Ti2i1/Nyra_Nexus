package core

import "errors"

type CredentialSettings struct {
	ID       string `json:"id"`
	Key      string `json:"key"`
	Remember bool   `json:"remember"`
}
type CredentialStatus struct {
	Configured bool `json:"configured"`
	Remembered bool `json:"remembered"`
	Supported  bool `json:"supported"`
}

func (s *Store) credentialStatus(id string) (CredentialStatus, error) {
	p, e := s.provider(id)
	if e != nil {
		return CredentialStatus{}, e
	}
	var n int
	e = s.db.QueryRow("SELECT COUNT(*) FROM provider_secrets WHERE id=? AND endpoint=?", id, p.Endpoint).Scan(&n)
	return CredentialStatus{s.keyFor(id, p.Endpoint) != "", n > 0, persistentCredentials}, e
}
func (s *Store) configureCredential(p CredentialSettings) error {
	if len(p.ID) != 32 || !validKey(p.Key) {
		return errors.New("invalid credential")
	}
	v, e := s.provider(p.ID)
	if e != nil {
		return e
	}
	if v.Endpoint == "codex://local" && p.Key != "" {
		return errors.New("Codex CLI uses its own login, not a Nyra API key")
	}
	if p.Key != "" && p.Remember {
		if !persistentCredentials {
			return errors.New("persistent credentials unavailable; use session-only")
		}
		cipher, e := cryptCredential([]byte(p.Key), []byte(p.ID+"|"+v.Endpoint), true)
		if e != nil {
			return e
		}
		_, e = s.db.Exec("INSERT INTO provider_secrets(id,endpoint,cipher) VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET endpoint=excluded.endpoint,cipher=excluded.cipher", p.ID, v.Endpoint, cipher)
		if e != nil {
			return e
		}
	} else {
		if _, e = s.db.Exec("DELETE FROM provider_secrets WHERE id=?", p.ID); e != nil {
			return e
		}
	}
	if err := s.setSessionCredential(ProviderCredential{p.ID, p.Key}); err != nil {
		return err
	}
	s.providerMonitor.invalidate(p.ID)
	return nil
}
