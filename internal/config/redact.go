package config

type RedactedSource struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Host        string `json:"host,omitempty"`
	Port        int    `json:"port,omitempty"`
	Database    string `json:"database,omitempty"`
	User        string `json:"user,omitempty"`
	Origin      string `json:"origin"`
	HasPassword bool   `json:"has_password"`
	HasDSN      bool   `json:"has_dsn"`
}

func Redact(name string, resolved ResolvedSource) RedactedSource {
	source := resolved.Source
	return RedactedSource{
		Name:        name,
		Type:        source.Type,
		Host:        source.Host,
		Port:        source.Port,
		Database:    source.Database,
		User:        source.User,
		Origin:      resolved.Origin,
		HasPassword: source.Password != "",
		HasDSN:      source.DSN != "",
	}
}
