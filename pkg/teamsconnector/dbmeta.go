package teamsconnector

import "maunium.net/go/mautrix/bridgev2/database"

func (tc *TeamsConnector) GetDBMetaTypes() database.MetaTypes {
	return database.MetaTypes{
		Ghost: func() any { return &struct{}{} },
		Message: func() any { return &struct{}{} },
		Reaction: func() any { return &struct{}{} },
		Portal: func() any { return &struct{}{} },
		UserLogin: func() any { return &struct{}{} },
	}
}

