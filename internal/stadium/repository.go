package stadium

import (
	"fmt"
	"strings"
	"teste-project/internal/config"
	"teste-project/internal/utils"
)

func FindById(id string) (Stadium, error) {

	var stadium Stadium

	databaseConnection := config.GetConnection()

	query := "SELECT * FROM stadium WHERE id = ?"

	fmt.Println(query)

	queryResult, error := databaseConnection.Query(query, id)

	if error != nil {
		return stadium, error
	}

	defer queryResult.Close()

	if queryResult.Next() {
		scanError := queryResult.Scan(&stadium.Id, &stadium.Name)

		if scanError != nil {
			return stadium, scanError
		}
	}

	return stadium, nil
}

func ExistsById(id string) (bool, error) {

	databaseConnection := config.GetConnection()

	query := "SELECT 1 FROM stadium WHERE id = ?"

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

func ExistsByName(stadium Stadium) (bool, error) {

	databaseConnection := config.GetConnection()

	query := "SELECT 1 FROM stadium WHERE name = ? AND NOT id = ?"

	fmt.Println(query)

	queryResult, error := databaseConnection.Query(query, stadium.Name, stadium.Id)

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

func Save(stadium Stadium) (Stadium, error) {
	databaseConnection := config.GetConnection()
	stadium.Id = utils.GenerateUUID()
	stadium.Name = strings.ToUpper(stadium.Name)

	query := `INSERT INTO stadium(id, name) VALUE(?, ?)`
	fmt.Println(query)

	rows, error := databaseConnection.Query(query, stadium.Id, stadium.Name)

	if error != nil {
		return Stadium{}, error
	}

	defer rows.Close()

	return stadium, nil
}

func Update(stadium Stadium) (Stadium, error) {
	databaseConnection := config.GetConnection()
	stadium.Name = strings.ToUpper(stadium.Name)

	query := `UPDATE stadium SET name = ? WHERE id = ?`

	fmt.Println(query)

	_, error := databaseConnection.Query(query, stadium.Name, stadium.Id)

	if error != nil {
		return Stadium{}, error
	}

	return stadium, nil
}

func FindAll(pagination utils.Pagination) (utils.Paginated, error) {
	databaseConnection := config.GetConnection()

	limit := pagination.Size
	offset := (pagination.Page - 1) * limit
	query := fmt.Sprintf(`SELECT * FROM stadium ORDER BY name %s LIMIT ? OFFSET ?`, strings.ToUpper(pagination.Sort))

	fmt.Println(query)

	rows, error := databaseConnection.Query(query, limit, offset)

	if error != nil {
		return utils.Paginated{}, error
	}

	defer rows.Close()

	rowsPagination, rowsPaginationError := databaseConnection.Query("SELECT COUNT(*) FROM stadium")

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
		var stadium Stadium

		scanError := rows.Scan(&stadium.Id, &stadium.Name)

		if scanError != nil {
			return utils.Paginated{}, error
		}

		paginated.Content = append(paginated.Content, stadium)
	}

	return paginated, nil
}


