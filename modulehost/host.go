package modulehost

import (
	"context"
	"strings"

	agentsdk "github.com/domainry/domainry-agent-sdk"
	ormmigration "github.com/domainry/domainry-orm/migration"
	"github.com/domainry/domainry-orm/sqlhost"
)

type Database = sqlhost.Database

type Dialect interface {
	Identifier(string) string
	Table(string) string
	Placeholder(int) string
	Insert(string, []string) string
}

type SchemaMigration = ormmigration.Migration

type MigrationRegistrar interface {
	Driver() string
	Schema() string
	ApplyOwnedMigrations(context.Context, string, []SchemaMigration) error
}

type Host interface {
	RuntimeID() string
	Database() Database
	Dialect() Dialect
	Migrations() MigrationRegistrar
	ConversationSourceVerifier() agentsdk.ConversationSourceVerifier
}

func Validate(host Host) bool {
	return host != nil && strings.TrimSpace(host.RuntimeID()) != "" && host.Database() != nil && host.Dialect() != nil && host.Migrations() != nil && host.ConversationSourceVerifier() != nil
}
