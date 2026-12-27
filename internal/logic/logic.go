// Package logic is the unified side-effect import surface for service implementations.
//
// Each logic subpackage registers its implementation into internal/service from init().
// Import this package once from application entrypoints instead of scattering blank imports
// across main/cmd/tests.
package logic

import (
	_ "github.com/wavexzore/clavis/internal/logic/access"
	_ "github.com/wavexzore/clavis/internal/logic/apikey"
	_ "github.com/wavexzore/clavis/internal/logic/audit"
	_ "github.com/wavexzore/clavis/internal/logic/auditquery"
	_ "github.com/wavexzore/clavis/internal/logic/auth"
	_ "github.com/wavexzore/clavis/internal/logic/authsession"
	_ "github.com/wavexzore/clavis/internal/logic/automigrate"
	_ "github.com/wavexzore/clavis/internal/logic/bizctx"
	_ "github.com/wavexzore/clavis/internal/logic/config"
	_ "github.com/wavexzore/clavis/internal/logic/email"
	_ "github.com/wavexzore/clavis/internal/logic/emailverification"
	_ "github.com/wavexzore/clavis/internal/logic/invitation"
	_ "github.com/wavexzore/clavis/internal/logic/lifecycle"
	_ "github.com/wavexzore/clavis/internal/logic/membership"
	_ "github.com/wavexzore/clavis/internal/logic/oauth"
	_ "github.com/wavexzore/clavis/internal/logic/passwordauth"
	_ "github.com/wavexzore/clavis/internal/logic/platformadmin"
	_ "github.com/wavexzore/clavis/internal/logic/rbac"
	_ "github.com/wavexzore/clavis/internal/logic/systemconfigadmin"
	_ "github.com/wavexzore/clavis/internal/logic/systemsetup"
	_ "github.com/wavexzore/clavis/internal/logic/tenant"
	_ "github.com/wavexzore/clavis/internal/logic/totp"
	_ "github.com/wavexzore/clavis/internal/logic/user"
)
