//
// config.go
//
package smtp

import (
    "crypto/tls"
    "fmt"
    "time"

    internalTypes "github.com/k4k3ru-hub/mail/client/go/internal/types"
)


const (
    defaultConnectTimeout = 10 * time.Second
    defaultSendTimeout    = 30 * time.Second
)


type Config struct {
    Host string
    Port int

    Username   string
    Password   string
    AuthMethod AuthMethod
    Security   Security

    From internalTypes.Address

    // LocalName controls the hostname sent with EHLO/HELO.
    // When empty, net/smtp uses "localhost".
    LocalName string

    // TLSConfig is cloned by NewClient before use.
    // When ServerName is empty, Host is used. When MinVersion is zero,
    // TLS 1.2 is selected as the minimum version.
    TLSConfig *tls.Config

    ConnectTimeout time.Duration
    SendTimeout    time.Duration
}


//
// Normalize config.
//
func normalizeConfig(config Config) Config {
    if config.Security == "" {
        config.Security = SecuritySTARTTLS
    }

    if config.Port == 0 {
        switch config.Security {
        case SecurityTLS:
            config.Port = 465
        case SecurityNone:
            config.Port = 25
        default:
            config.Port = 587
        }
    }

    if config.AuthMethod == "" {
        if config.Username == "" && config.Password == "" {
            config.AuthMethod = AuthMethodNone
        } else {
            config.AuthMethod = AuthMethodPlain
        }
    }

    if config.ConnectTimeout == 0 {
        config.ConnectTimeout = defaultConnectTimeout
    }
    if config.SendTimeout == 0 {
        config.SendTimeout = defaultSendTimeout
    }

    if config.TLSConfig != nil {
        config.TLSConfig = config.TLSConfig.Clone()
    } else {
        config.TLSConfig = &tls.Config{}
    }
    if config.TLSConfig.ServerName == "" {
        config.TLSConfig.ServerName = config.Host
    }
    if config.TLSConfig.MinVersion == 0 {
        config.TLSConfig.MinVersion = tls.VersionTLS12
    }

    return config
}


//
// Validate config.
//
func validateConfig(config Config) error {
    if config.Host == "" {
        return fmt.Errorf("missing required parameter: host=empty")
    }
    if config.Port < 1 || config.Port > 65535 {
        return fmt.Errorf("invalid parameter: port=%d", config.Port)
    }
    if err := config.Security.Validate(); err != nil {
        return err
    }
    if err := config.AuthMethod.Validate(); err != nil {
        return err
    }
    if config.AuthMethod != AuthMethodNone {
        if config.Username == "" {
            return fmt.Errorf("missing required parameter: username=empty")
        }
        if config.Password == "" {
            return fmt.Errorf("missing required parameter: password=empty")
        }
    }
    if config.ConnectTimeout < 0 {
        return fmt.Errorf("invalid parameter: connect_timeout=%q", config.ConnectTimeout)
    }
    if config.SendTimeout < 0 {
        return fmt.Errorf("invalid parameter: send_timeout=%q", config.SendTimeout)
    }
    if config.From.Email == "" {
        return fmt.Errorf("missing required parameter: from_email=empty")
    }
    if err := config.From.Validate(); err != nil {
        return err
    }

    return nil
}


