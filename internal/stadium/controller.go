package stadium

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"teste-project/internal/utils"
)

func StartController() {

	http.HandleFunc("/stadium", func(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
		switch httpRequest.Method {
		case "POST":
			createStadium(httpResponseWriter, httpRequest)
		case "PUT":
			updateStadium(httpResponseWriter, httpRequest)
		default:
			utils.HttpErrorResponse(httpResponseWriter, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/stadium/{id}", getStadium)
	http.HandleFunc("/stadium/findAll", getAllStadium)
}

func getStadium(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
	clubId := httpRequest.PathValue("id")

	if utils.IsEmpty(clubId) {
		utils.HttpErrorResponse(httpResponseWriter, "Id is required", http.StatusBadRequest)
		return
	}

	if httpRequest.Method != "GET" {
		utils.HttpErrorResponse(httpResponseWriter, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	stadium, error := FindById(clubId)

	if error != nil {
		fmt.Println("Error trying to bring stadium: ", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to bring stadium", http.StatusInternalServerError)
		return
	}

	if stadium == (Stadium{}) {
		utils.HttpErrorResponse(httpResponseWriter, "Not Found", http.StatusNotFound)
		return
	}

	stadiumResponse, marshalError := json.Marshal(stadium)

	if marshalError != nil {
		fmt.Println("Error trying to marshal stadium: ", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to marshal stadium", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.Write(stadiumResponse)
}

func createStadium(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {

	body, error := io.ReadAll(httpRequest.Body)

	if error != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error to read body", http.StatusInternalServerError)
		return
	}

	defer httpRequest.Body.Close()

	if len(body) == 0 {
		utils.HttpErrorResponse(httpResponseWriter, "Body is required", http.StatusBadRequest)
		return
	}

	var stadiumRequest Stadium

	marshalError := json.Unmarshal(body, &stadiumRequest)

	if marshalError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error to convert body to json", http.StatusInternalServerError)
		return
	}

	if utils.IsEmpty(stadiumRequest.Name) {
		utils.HttpErrorResponse(httpResponseWriter, "Name is required", http.StatusBadRequest)
		return
	}

	if len(stadiumRequest.Name) < 3 {
		utils.HttpErrorResponse(httpResponseWriter, "Name is must have more than 3 letters", http.StatusBadRequest)
		return
	}

	stadiumExists, stadiumExistsError := ExistsByName(stadiumRequest)

	if stadiumExistsError != nil {
		fmt.Println("Error to find stadium at database: ", stadiumExistsError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error to find stadium at database", http.StatusInternalServerError)
		return
	}

	if stadiumExists {
		utils.HttpErrorResponse(httpResponseWriter, "A stadium with this name already exists", http.StatusConflict)
		return
	}

	stadiumCreated, stadiumCreatedError := Save(stadiumRequest)

	if stadiumCreatedError != nil {
		fmt.Println("Error to create stadium at database: ", stadiumCreatedError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error to create stadium at database", http.StatusInternalServerError)
		return
	}

	stadiumCreatedJson, stadiumCreatedJsonError := json.Marshal(stadiumCreated)

	if stadiumCreatedJsonError != nil {
		fmt.Println("Error to convert stadium created to json ", stadiumCreatedJsonError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error to convert stadium created to json", http.StatusInternalServerError)
		return
	}
	httpResponseWriter.WriteHeader(http.StatusCreated)
	httpResponseWriter.Write([]byte(stadiumCreatedJson))

}

func updateStadium(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
	body, error := io.ReadAll(httpRequest.Body)

	if error != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error to read body", http.StatusInternalServerError)
		return
	}

	defer httpRequest.Body.Close()

	if len(body) == 0 {
		utils.HttpErrorResponse(httpResponseWriter, "Body is required", http.StatusBadRequest)
		return
	}

	var stadiumRequest Stadium

	marshalError := json.Unmarshal(body, &stadiumRequest)

	if marshalError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error to convert body to json", http.StatusInternalServerError)
		return
	}

	if utils.IsEmpty(stadiumRequest.Name) {
		utils.HttpErrorResponse(httpResponseWriter, "Name is required", http.StatusBadRequest)
		return
	}

	if len(stadiumRequest.Name) < 3 {
		utils.HttpErrorResponse(httpResponseWriter, "Name is must have more than 3 letters", http.StatusBadRequest)
		return
	}

	stadiumExists, stadiumExistsError := ExistsById(stadiumRequest.Id)

	if stadiumExistsError != nil {
		fmt.Println("Error to find stadium at database: ", stadiumExistsError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error to find stadium at database", http.StatusInternalServerError)
		return
	}

	if !stadiumExists {
		utils.HttpErrorResponse(httpResponseWriter, "Can not update a stadium that does not exists", http.StatusNotFound)
		return
	}

	duplicatedStadium, duplicatedStadiumError := ExistsByName(stadiumRequest)

	if duplicatedStadiumError != nil {
		fmt.Println("Error to find duplicated stadium at database: ", duplicatedStadiumError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error to find duplicated stadium at database", http.StatusInternalServerError)
		return
	}

	if duplicatedStadium {
		utils.HttpErrorResponse(httpResponseWriter, "A stadium with this name already exists", http.StatusConflict)
		return
	}

	stadiumCreated, stadiumCreatedError := Update(stadiumRequest)

	if stadiumCreatedError != nil {
		fmt.Println("Error to create stadium at database: ", stadiumCreatedError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error to create stadium at database", http.StatusInternalServerError)
		return
	}

	stadiumCreatedJson, stadiumCreatedJsonError := json.Marshal(stadiumCreated)

	if stadiumCreatedJsonError != nil {
		fmt.Println("Error to convert stadium created to json ", stadiumCreatedJsonError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error to convert stadium created to json", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.Write([]byte(stadiumCreatedJson))
}

func getAllStadium(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {

	if httpRequest.Method != "GET" {
		utils.HttpErrorResponse(httpResponseWriter, "Methot Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	body, _ := io.ReadAll(httpRequest.Body)

	defer httpRequest.Body.Close()

	var pagination utils.Pagination
	json.Unmarshal(body, &pagination)

	pagination.DefineDefaultValuesIfEmpty()

	fmt.Println("Pagination ", pagination)

	stadiumsPaginated, error := FindAll(pagination)

	if error != nil {
		fmt.Println("Error trying to get stadiums ", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to get stadiums", http.StatusInternalServerError)
		return
	}

	stadiumsResponse, marshalError := json.Marshal(stadiumsPaginated)

	if marshalError != nil {
		fmt.Println("Error converting stadiums response to json ", marshalError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error converting stadiums response to json", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.Write(stadiumsResponse)
}
