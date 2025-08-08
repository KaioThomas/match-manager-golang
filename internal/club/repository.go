package club

import (
	"fmt"
	"strings"
	"teste-project/internal/config"
	"teste-project/internal/utils"
)

func FindById(id string) (Club, error) {

	var club Club

	databaseConnection := config.GetConnection()

	query := "SELECT * FROM club WHERE id = ?"

	fmt.Println(query)

	queryResult, error := databaseConnection.Query(query, id)

	if error != nil {
		return club, error
	}

	defer queryResult.Close()

	if queryResult.Next() {
		scanError := queryResult.Scan(&club.Id, &club.Name, &club.StateAcronym, &club.CreationDate, &club.Active)

		if scanError != nil {
			return club, scanError
		}
	}

	return club, nil
}

func ExistsById(id string) (bool, error) {

	databaseConnection := config.GetConnection()

	query := "SELECT 1 FROM club WHERE id = ?"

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

func ExistsClubEqual(club Club) (bool, error) {

	databaseConnection := config.GetConnection()

	query := "SELECT 1 FROM club WHERE name = ? AND state_acronym = ? AND NOT id = ?"

	fmt.Println(query)

	queryResult, error := databaseConnection.Query(query, club.Name, club.StateAcronym, club.Id)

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

func Save(club Club) (Club, error) {
	databaseConnection := config.GetConnection()
	club.Id = utils.GenerateUUID()
	club.Name = strings.ToUpper(club.Name)
	club.StateAcronym = strings.ToUpper(club.StateAcronym)

	query := `INSERT INTO club(id, name, state_acronym, creation_date, active) VALUE(?, ?, ?, ?, ?)`

	fmt.Println(query)

	rows, error := databaseConnection.Query(query, club.Id, club.Name, club.StateAcronym, club.CreationDate, club.Active)

	if error != nil {
		return Club{}, error
	}

	defer rows.Close()

	return club, nil
}

func Update(club Club) (Club, error) {
	databaseConnection := config.GetConnection()
	club.Name = strings.ToUpper(club.Name)
	club.StateAcronym = strings.ToUpper(club.StateAcronym)

	query := `UPDATE club SET name = ?, state_acronym = ?, creation_date = ?, active = ? WHERE id = ?`

	fmt.Println(query)

	rows, error := databaseConnection.Query(query, club.Name, club.StateAcronym, club.CreationDate, club.Active, club.Id)

	if error != nil {
		return Club{}, error
	}

	defer rows.Close()

	return club, nil
}

func FindAll(pagination utils.Pagination) (utils.Paginated, error) {

	databaseConnection := config.GetConnection()

	limit := pagination.Size
	offset := (pagination.Page - 1) * limit
	query := fmt.Sprintf(`SELECT * FROM club ORDER BY name %s, state_acronym %s, active %s LIMIT ? OFFSET ?`, strings.ToUpper(pagination.Sort), strings.ToUpper(pagination.Sort), strings.ToUpper(pagination.Sort))

	fmt.Println(query)

	rows, error := databaseConnection.Query(query, limit, offset)

	if error != nil {
		return utils.Paginated{}, error
	}

	defer rows.Close()

	rowsPagination, rowsPaginationError := databaseConnection.Query("SELECT COUNT(*) FROM club")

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
		var club Club

		scanError := rows.Scan(&club.Id, &club.Name, &club.StateAcronym, &club.CreationDate, &club.Active)

		if scanError != nil {
			return utils.Paginated{}, error
		}

		paginated.Content = append(paginated.Content, club)
	}

	return paginated, nil
}
