package match

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"teste-project/internal/club"
	"teste-project/internal/stadium"
	"teste-project/internal/utils"
	"time"
)

func StartController() {
	http.HandleFunc("/match", func(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
		switch httpRequest.Method {
		case "POST":
			createMatch(httpResponseWriter, httpRequest)
		case "PUT":
			updateMatch(httpResponseWriter, httpRequest)
		default:
			utils.HttpErrorResponse(httpResponseWriter, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/match/{id}", func(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
		switch httpRequest.Method {
		case "GET":
			getMatch(httpResponseWriter, httpRequest)
		case "DELETE":
			deleteMatch(httpResponseWriter, httpRequest)
		default:
			utils.HttpErrorResponse(httpResponseWriter, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/match/findAll", getAllMatch)
}

func createMatch(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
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

	var matchRequest Match

	unmarshalError := json.Unmarshal(body, &matchRequest)

	if unmarshalError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to convert body to match", http.StatusBadRequest)
		return
	}

	validationError := checkMatchRequestFields(matchRequest) 

	if validationError != nil {
		utils.HttpErrorResponse(httpResponseWriter, validationError.Error(), http.StatusBadRequest)
		return
	}

	homeClub, findHomeClubError := club.FindById(matchRequest.HomeClubId)

	if findHomeClubError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to find home club", http.StatusInternalServerError)
		return
	}

	if homeClub == (club.Club{}) {
		utils.HttpErrorResponse(httpResponseWriter, "Home club does not exists", http.StatusBadRequest)
		return
	}

	visitingClub, findVisitingClubError := club.FindById(matchRequest.VisitingClubId)

	if findVisitingClubError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to find visiting club", http.StatusInternalServerError)
		return
	}

	if visitingClub == (club.Club{}) {
		utils.HttpErrorResponse(httpResponseWriter, "Visiting club does not exist", http.StatusBadRequest)
		return
	}

	stadium, findStadiumError := stadium.ExistsById(matchRequest.StadiumId)

	if findStadiumError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to find stadium", http.StatusBadRequest)
		return
	}

	if !stadium {
		utils.HttpErrorResponse(httpResponseWriter, "Stadium club does not exist", http.StatusBadRequest)
		return
	}

	visitingClubCreationDateParsed, visitingClubCreationDateParsedError := utils.DateStringToTime(visitingClub.CreationDate)

	if visitingClubCreationDateParsedError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error parsing visiting club creation date", http.StatusInternalServerError)
		return
	}

	matchDateTime, matchDateTimeError := utils.DateTimeStringToTime(matchRequest.DateTime)

	if matchDateTimeError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error parsing matchRequest date time", http.StatusInternalServerError)
		return
	}

	if matchDateTime.Before(visitingClubCreationDateParsed) {
		utils.HttpErrorResponse(httpResponseWriter, "Visiting club date can't be before match date ", http.StatusConflict)
		return
	}

	homrClubCreationDateParsed, homrClubCreationDateParsedError := utils.DateStringToTime(homeClub.CreationDate)

	if homrClubCreationDateParsedError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error parsing visiting club creation date", http.StatusInternalServerError)
		return
	}

	if matchDateTime.Before(homrClubCreationDateParsed) {
		utils.HttpErrorResponse(httpResponseWriter, "Home club date can't be before match date", http.StatusConflict)
		return
	}

	if !homeClub.Active {
		utils.HttpErrorResponse(httpResponseWriter, "Home club must be active", http.StatusConflict)
		return
	}

	if !visitingClub.Active {
		utils.HttpErrorResponse(httpResponseWriter, "Visiting club must be active", http.StatusConflict)
		return
	}

	existsHomeClubMatchLessThan48Hours, existsHomeClubMatchLessThan48HoursError := ExistsMatchLessThan48HoursFromhDateTime(homeClub.Id, matchRequest.DateTime)

	if existsHomeClubMatchLessThan48HoursError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to check if home club interval from last match is 48 hours", http.StatusInternalServerError)
		return
	}

	if existsHomeClubMatchLessThan48Hours {
		utils.HttpErrorResponse(httpResponseWriter, "Home club interval from last match is 48 hours", http.StatusConflict)
		return
	}

	existsVisitingClubMatchLessThan48Hours, existsVisitingClubMatchLessThan48HoursError := ExistsMatchLessThan48HoursFromhDateTime(visitingClub.Id, matchRequest.DateTime)

	if existsVisitingClubMatchLessThan48HoursError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to check if Visiting club interval from last match is 48 hours", http.StatusInternalServerError)
		return
	}

	if existsVisitingClubMatchLessThan48Hours {
		utils.HttpErrorResponse(httpResponseWriter, "Visiting club interval from last match is 48 hours", http.StatusConflict)
		return
	}

	existsMatchOnStadiumAtDate, existsMatchOnStadiumAtDateError := ExistsMatchInStadiumAtDateTime(matchRequest.DateTime, matchRequest.StadiumId)

	if existsMatchOnStadiumAtDateError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to check if stadium has match at same day", http.StatusInternalServerError)
		return
	}

	if existsMatchOnStadiumAtDate {
		utils.HttpErrorResponse(httpResponseWriter, "Stadium already has match at this date", http.StatusConflict)
		return
	}

	createdMatch, createdMatchError := Save(matchRequest)

	if createdMatchError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error when trying to create a match", http.StatusInternalServerError)
		return
	}

	createMatchResponse, createMatchResponseError := json.Marshal(createdMatch)

	if createMatchResponseError != nil {
		utils.HttpErrorResponse(httpResponseWriter, "Error when converting match response to json", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.WriteHeader(http.StatusCreated)
	httpResponseWriter.Write(createMatchResponse)
}

func updateMatch(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {

}

func getMatch(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
	matchId := httpRequest.PathValue("id")

	if utils.IsEmpty(matchId) {
		utils.HttpErrorResponse(httpResponseWriter, "Id is required", http.StatusBadRequest)
		return
	}

	match, error := FindById(matchId)

	if error != nil {
		fmt.Println("Error trying to bring match: ", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to bring match", http.StatusInternalServerError)
		return
	}

	if match == (Match{}) {
		utils.HttpErrorResponse(httpResponseWriter, "Not Found", http.StatusNotFound)
		return
	}

	matchResponse, marshalError := json.Marshal(match)

	if marshalError != nil {
		fmt.Println("Error trying to marshal match: ", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to marshal match", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.Write(matchResponse)
}

func deleteMatch(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {
	matchId := httpRequest.PathValue("id")

	if utils.IsEmpty(matchId) {
		utils.HttpErrorResponse(httpResponseWriter, "Id is required", http.StatusBadRequest)
		return
	}

	matchExists, error := ExistsById(matchId)

	if error != nil {
		fmt.Println("Error trying to bring match: ", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to bring match", http.StatusInternalServerError)
		return
	}

	if !matchExists {
		utils.HttpErrorResponse(httpResponseWriter, "Match Not Found", http.StatusNotFound)
		return
	}

	marshalError := DeleteMatch(matchId)

	if marshalError != nil {
		fmt.Println("Error trying to marshal match: ", error.Error())
		utils.HttpErrorResponse(httpResponseWriter, "Error trying to marshal match", http.StatusInternalServerError)
		return
	}

	httpResponseWriter.WriteHeader(http.StatusNoContent)
}

func getAllMatch(httpResponseWriter http.ResponseWriter, httpRequest *http.Request) {

}

func checkMatchRequestFields(matchRequest Match) error {

	if utils.IsEmpty(matchRequest.HomeClubId) {
		return errors.New("invalid home club id")
	}

	if utils.IsEmpty(matchRequest.StadiumId) {
		return errors.New("invalid stadium club id")
	}

	if utils.IsEmpty(matchRequest.VisitingClubId) {
		return errors.New("invalid visiting club id")
	}

	if matchRequest.HomeClubGoals == nil {
		return errors.New("invalid home club goals")
	}

	if matchRequest.VisitingClubGoals == nil {
		return errors.New("visiting club goals is required")
	}

	if *matchRequest.HomeClubGoals < 0 {
		return errors.New("home club goals is required")
	}

	if *matchRequest.VisitingClubGoals < 0 {
		return errors.New("invalid visiting club goals")
	}

	if matchRequest.HomeClubId == matchRequest.VisitingClubId {
		return errors.New("the clubs can't be the same")
	}

	dateParsed, dateParsedError := utils.DateTimeStringToTime(matchRequest.DateTime)

	if utils.IsEmpty(matchRequest.DateTime) || dateParsedError != nil {
		return errors.New("invalid date time")
	}

	if dateParsed.After(time.Now()) {
		return errors.New("the match date can't be in the future")
	}

	return nil
}
