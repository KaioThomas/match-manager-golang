package club

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"teste-project/internal/utils"
	"time"
)

func StartController() {
	http.HandleFunc("/club", func(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
		switch httpRequest.Method {
			case "POST":
				createClub(httpResponseWriter, httpRequest)
			case "PUT":
				updateClub(httpResponseWriter, httpRequest)
			default:
				utils.HttpErrorResponse(httpResponseWriter, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/club/{id}", func (httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
		switch httpRequest.Method {
			case "GET":
				getClub(httpResponseWriter, httpRequest)
			case "DELETE":
				deleteClub(httpResponseWriter, httpRequest)
			default:
				utils.HttpErrorResponse(httpResponseWriter, "Method Not Allowed", http.StatusMethodNotAllowed)
		}		
				
	})
	http.HandleFunc("/club/findAll", getAllClub)
}

func deleteClub(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
	clubId := httpRequest.PathValue("id")

	if utils.IsEmpty(clubId) {
		utils.HttpErrorResponse(httpResponseWriter, "Id is invalid", http.StatusBadRequest)
		return
	}

	club, error := FindById(clubId)

	if error != nil {
		fmt.Println("Error trying to find club", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to find club", http.StatusInternalServerError)
		return
	}

	if club == (Club{}) {
		utils.HttpErrorResponse(httpResponseWriter, "Club not found", http.StatusNotFound)
		return
	}

	club.Active = false

	deletedClub, errorDeletingClub := Update(club)

	if errorDeletingClub != nil {
		fmt.Println("Error trying to delete club", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to delete club", http.StatusInternalServerError)
		return
	}

	_, errorMarshal := json.Marshal(deletedClub)

	if errorMarshal != nil {
		fmt.Println("Error trying to convert deleted club to json", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to convert deleted club to json", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.WriteHeader(http.StatusNoContent)
}

func getClub(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {

	clubId := httpRequest.PathValue("id")

	if utils.IsEmpty(clubId) {
		utils.HttpErrorResponse(httpResponseWriter, "Id is invalid", http.StatusBadRequest)
		return
	}

	club, error := FindById(clubId)

	if error != nil {
		fmt.Println("Error trying to find club", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to find club", http.StatusInternalServerError)
		return
	}

	if club == (Club{}) {
		utils.HttpErrorResponse(httpResponseWriter, "Club not found", http.StatusNotFound)
		return
	}

	clubResponse, errorMarshal := json.Marshal(club)

	if errorMarshal != nil {
		fmt.Println("Error trying to convert club to json", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to convert club to json", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.Write([]byte(clubResponse))

}

func createClub(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
	body, error := io.ReadAll(httpRequest.Body)

	if error != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error to read body", http.StatusBadRequest)
		return
	}

	defer httpRequest.Body.Close()

	if len(body) == 0 {
		utils.HttpErrorResponse(httpResponseWriter, "Body is required", http.StatusBadRequest)
		return
	}

	var clubRequest Club

	unmarshalError := json.Unmarshal(body, &clubRequest)

	if unmarshalError != nil {
		fmt.Println("Error trying to convert request to json", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to convert request to json", http.StatusInternalServerError)
		return
	}

	validationError := checkClubRequestFields(clubRequest)

	if validationError != nil {
		utils.HttpErrorResponse(httpResponseWriter, validationError.Error(), http.StatusBadRequest)
		return
	}

	duplicatedclub, duplicatedClubError := ExistsClubEqual(clubRequest)

	if duplicatedClubError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error checking if exists other club with the same name and acronym state", http.StatusInternalServerError)
		return
	}

	if duplicatedclub {
		utils.HttpErrorResponse(httpResponseWriter, "A club with this name and acronym state already exists", http.StatusConflict)
		return
	}

	clubResponse, errorFindingClub := Save(clubRequest)

	if errorFindingClub != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error finding club", http.StatusInternalServerError)
		return
	}

	clubResponseJson, errorMarshal := json.Marshal(clubResponse)

	if errorMarshal != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error converting club response to json", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.WriteHeader(http.StatusCreated)
	httpResponseWriter.Write([]byte(clubResponseJson))

}

func updateClub(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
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

	var clubRequest Club

	unmarshalError := json.Unmarshal(body, &clubRequest)

	if unmarshalError != nil {
		fmt.Println("Error trying to convert request to json", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to convert request to json", http.StatusBadRequest)
		return
	}

	if utils.IsEmpty(clubRequest.Id) {
		utils.HttpErrorResponse(httpResponseWriter, "Id is invalid", http.StatusBadRequest)
		return
	}

	validationError := checkClubRequestFields(clubRequest)

	if validationError != nil {
		utils.HttpErrorResponse(httpResponseWriter, validationError.Error(), http.StatusBadRequest)
		return
	}

	existsClub, existsclubError := ExistsById(clubRequest.Id)

	if existsclubError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error checking if club exists", http.StatusInternalServerError)
		return
	}

	if !existsClub {
		utils.HttpErrorResponse(httpResponseWriter, "Error club does not exists", http.StatusNotFound)
		return
	}

	duplicatedclub, duplicatedClubError := ExistsClubEqual(clubRequest)

	if duplicatedClubError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error checking if exists other club with the same name and acronym state", http.StatusInternalServerError)
		return
	}

	if duplicatedclub {
		utils.HttpErrorResponse(httpResponseWriter, "A club with this name and acronym state already exists", http.StatusConflict)
		return
	}

	clubResponse, errorFindingClub := Update(clubRequest)

	if errorFindingClub != nil {
		fmt.Println(error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error updating club", http.StatusInternalServerError)
		return
	}

	clubResponseJson, errorMarshal := json.Marshal(clubResponse)

	if errorMarshal != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error converting club response to json", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.WriteHeader(http.StatusCreated)
	httpResponseWriter.Write([]byte(clubResponseJson))
}

func getAllClub(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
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

	clubPaginated, error := FindAll(pagination)

	if error != nil {
		fmt.Println("Error trying to get clubs ", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to get clubs", http.StatusInternalServerError)
		return
	}

	clubsResponse, marshalError := json.Marshal(clubPaginated)

	if marshalError != nil {
		fmt.Println("Error converting clubs response to json ", marshalError.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error converting clubs response to json", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.Write(clubsResponse)
}

func checkClubRequestFields(clubRequest Club) error {

	if utils.IsEmpty(clubRequest.Name) {
		return errors.New("invalid Name")
	}

	if len(clubRequest.Name) < 2 {
		return errors.New("name length mus be greater or equal 2")
	}

	if !isValidStateAcronym(clubRequest.StateAcronym) {
		return errors.New("invalid State Acronym")
	}

	dateParsed, parseError := utils.DateStringToTime(clubRequest.CreationDate)

	if parseError != nil {
		return errors.New("invalid Creation Date")
	}

	if dateParsed.After(time.Now()) {
		return errors.New("creation Date can't be in the future")
	}

	return nil
}

func isValidStateAcronym(stateAcronym string) bool {
	stateAcronymsArray := [27]string{
		"AC",
		"AL",
		"AP",
		"AM",
		"BA",
		"CE",
		"DF",
		"ES",
		"GO",
		"MA",
		"MT",
		"MS",
		"MG",
		"PA",
		"PB",
		"PR",
		"PE",
		"PI",
		"RJ",
		"RN",
		"RS",
		"RO",
		"RR",
		"SC",
		"SP",
		"SE",
		"TO"}

	if utils.IsEmpty(stateAcronym) || len(stateAcronym) != 2 {
		return false
	}

	var isValid bool
	var i int

	for !isValid || i < len(stateAcronymsArray) {
		if string(stateAcronymsArray[i]) == strings.ToUpper(stateAcronym) {
			isValid = true
		}
		i++
	}

	return isValid
}
