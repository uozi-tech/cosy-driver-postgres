# postgres
PostgresSQL driver for Cosy

## TLS

The connection uses `sslmode=disable` by default. To change it, give the settings a
`GetSSLMode() string` method that returns `disable`, `allow`, `prefer`, `require`, `verify-ca` or
`verify-full`. Only `verify-full` checks both the certificate and the host name. An empty value keeps
the default.

## Connection values

Host, user, password and database name are escaped, so they may contain spaces, quotes and
backslashes. Write them as they are, without quoting or escaping them yourself. Extra parameters such as
`TimeZone=...` behind the database name are no longer read as parameters.
