package repository

// DML queries
const (
	// Leagues CRUD
	QInsertLeague     = `INSERT INTO leagues (id, name, slug, region, created_by, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,now(),now())`
	QSelectLeagueByID = `SELECT id, name, slug, region, created_by, created_at, updated_at FROM leagues WHERE id=$1`
	QSelectLeagues    = `SELECT id, name, slug, region, created_by, created_at, updated_at FROM leagues ORDER BY created_at`
	QUpdateLeague     = `UPDATE leagues SET name=$2, slug=$3, region=$4, updated_at=now() WHERE id=$1`
	QDeleteLeague     = `DELETE FROM leagues WHERE id=$1`

	// Series CRUD
	QInsertSeries         = `INSERT INTO series (id, league_id, name, format, created_at, updated_at) VALUES ($1,$2,$3,$4,now(),now())`
	QSelectSeriesByLeague = `SELECT id, league_id, name, format, created_at, updated_at FROM series WHERE league_id=$1 ORDER BY created_at`
	QSelectSeriesByID     = `SELECT id, league_id, name, format, created_at, updated_at FROM series WHERE id=$1`
	QUpdateSeries         = `UPDATE series SET name=$2, format=$3, updated_at=now() WHERE id=$1`
	QDeleteSeries         = `DELETE FROM series WHERE id=$1`

	// Team Registrations
	QInsertTeamRegistration      = `INSERT INTO team_registrations (id, team_id, series_id, status, created_at) VALUES ($1,$2,$3,$4,now())`
	QSelectRegistrationsByTeam   = `SELECT id, team_id, series_id, status, created_at FROM team_registrations WHERE team_id=$1`
	QSelectRegistrationsBySeries = `SELECT id, team_id, series_id, status, created_at FROM team_registrations WHERE series_id=$1`
	QUpdateRegistrationStatus    = `UPDATE team_registrations SET status=$2 WHERE id=$1`
	QDeleteRegistration          = `DELETE FROM team_registrations WHERE id=$1`

	// Read-only queries for validation (assuming shared DB)
	QSelectTeamByID        = `SELECT id, club_id, name, format, created_at, updated_at FROM teams WHERE id=$1`
	QOwnerMembershipExists = `SELECT 1 FROM memberships WHERE user_id=$1 AND club_id=$2 AND role='owner' AND status='active' LIMIT 1`
)
