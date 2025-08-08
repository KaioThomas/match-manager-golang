package match

import (
	"fmt"
	"strings"
	"teste-project/internal/config"
	"teste-project/internal/utils"
)

func FindById(id string) (Match, error) {

	var match Match

	databaseConnection := config.GetConnection()

	query := "SELECT * FROM football_match WHERE id = ?"

	fmt.Println(query)

	queryResult, error := databaseConnection.Query(query, id)

	if error != nil {
		return match, error
	}

	defer queryResult.Close()

	if queryResult.Next() {
		scanError := queryResult.Scan(&match.Id, &match.HomeClubId, &match.HomeClubGoals, &match.VisitingClubId, &match.VisitingClubGoals, &match.StadiumId, &match.DateTime)

		if scanError != nil {
			return match, scanError
		}
	}

	return match, nil
}

func ExistsById(id string) (bool, error) {

	databaseConnection := config.GetConnection()

	query := "SELECT 1 FROM football_match WHERE id = ?"

	fmt.Println(query)

	queryResult, error := databaseConnection.Query(query, id)

	if error != nil {
		return false, error
	}

	defer queryResult.Close()

	if queryResult.Next() {
		return true, nil
	} else {
		return false, nil
	}
}

func Save(match Match) (Match, error) {
	databaseConnection := config.GetConnection()
	match.Id = utils.GenerateUUID()

	query := `INSERT INTO football_match(
					id, 
					home_club_id, 
					visiting_club_id, 
					home_club_goals, 
					visiting_club_goals, 
					stadium_id, 
					date_time) 
				VALUE(?, ?, ?, ?, ?, ?, ?)`

	fmt.Println(query)

	rows, error := databaseConnection.Query(query, match.Id, match.HomeClubId, match.VisitingClubId, match.HomeClubGoals, match.VisitingClubGoals, match.StadiumId, match.DateTime)

	if error != nil {
		return Match{}, error
	}

	defer rows.Close()

	return match, nil
}

func Update(match Match) (Match, error) {
	databaseConnection := config.GetConnection()

	query := `UPDATE soccer_match SET 
					home_club_id = ?, 
					visiting_club_id = ?, 
					home_club_goals = ?, 
					visiting_club_goals = ?, 
					stadium_id = ?, 
					date_time = ?
			   WHERE id = ?`

	fmt.Println(query)

	rows, error := databaseConnection.Query(query, match.HomeClubId, match.VisitingClubId, match.HomeClubGoals, match.VisitingClubGoals, match.StadiumId, match.DateTime)

	if error != nil {
		return Match{}, error
	}

	defer rows.Close()

	return match, nil
}

func FindAll(pagination utils.Pagination) (utils.Paginated, error) {

	databaseConnection := config.GetConnection()

	limit := pagination.Size
	offset := (pagination.Page - 1) * limit
	query := fmt.Sprintf(`
		SELECT 
			*
		FROM football_match
		ORDER BY home_club_goals %s, visiting_club_goals %s LIMIT ? OFFSET ?
	`, strings.ToUpper(pagination.Sort), strings.ToUpper(pagination.Sort))

	fmt.Println(query)

	rows, error := databaseConnection.Query(query, limit, offset)

	if error != nil {
		return utils.Paginated{}, error
	}

	defer rows.Close()

	rowsPagination, rowsPaginationError := databaseConnection.Query("SELECT COUNT(*) FROM football_match")

	if rowsPaginationError != nil {
		return utils.Paginated{}, error
	}

	defer rowsPagination.Close()

	var paginated utils.Paginated

	if rowsPagination.Next() {
		rowsPagination.Scan(&paginated.TotalSize)
		paginated.Page = pagination.Page
	}

	for rows.Next() {
		var match Match

		scanError := rows.Scan(match.HomeClubId, match.VisitingClubId, match.HomeClubGoals, match.VisitingClubGoals, match.StadiumId, match.DateTime)

		if scanError != nil {
			return utils.Paginated{}, error
		}

		paginated.Content = append(paginated.Content, match)
	}

	return paginated, nil
}

func DeleteMatch(id string) error {
	
	databaseConnection := config.GetConnection()

	query := "DELETE FROM football_match WHERE id = ?"

	fmt.Println(query)

	queryResult, error := databaseConnection.Query(query, id)

	if error != nil {
		return error
	}

	defer queryResult.Close()
	return nil
}

func ExistsMatchLessThan48HoursFromhDateTime(clubId string, dateTime string) (bool, error) {
	databaseConnection := config.GetConnection()

	query := "SELECT 1 FROM football_match WHERE ABS(TIMESTAMPDIFF(HOUR, ?, date_time)) < 48 AND (home_club_id = ? OR visiting_club_id = ?)"

	rows, error := databaseConnection.Query(query, dateTime, clubId, clubId)

	if error != nil {
		return false, error
	}

	defer rows.Close()

	if rows.Next() {
		return true, nil
	} else {
		return false, nil
	}
}

func ExistsMatchInStadiumAtDateTime(dateTime string, stadiumId string) (bool, error) {
	databaseConnection := config.GetConnection()

	query := "SELECT 1 FROM football_match WHERE DATE(?) = DATE(date_time) AND stadium_id = ?"

	rows, error := databaseConnection.Query(query, dateTime, stadiumId)

	if error != nil {
		return false, error
	}

	defer rows.Close()

	if rows.Next() {
		return true, nil
	} else {
		return false, nil
	}
}
