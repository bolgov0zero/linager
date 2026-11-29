-- +goose Up
-- The certificate of an https resource. "off": it is not checked (what every resource did before this change, so none of them stops
-- working); "pin": only the certificate with the fingerprint tls_pin is accepted (the default of a new resource); "verify": the
-- certificate must be valid for the name of the resource (a certificate of a public authority). An address with http has no certificate.
ALTER TABLE web_resources ADD COLUMN tls_mode text NOT NULL DEFAULT 'off' CHECK (tls_mode IN ('off', 'pin', 'verify'));
ALTER TABLE web_resources ADD COLUMN tls_pin text NOT NULL DEFAULT '';
