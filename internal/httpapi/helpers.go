package httpapi

import (
	"encoding/json"
	"net/http"
)

func ResponseWithErrorMessage(w http.ResponseWriter, err error, code int) {
	ResponseWithJsonBody(w, NewErrorDto(err), code)
}

func ResponseWithJsonBody(w http.ResponseWriter, jsonBody any, code int) {
	b, err := json.MarshalIndent(jsonBody, "", "	")
	if err != nil {
		panic(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(b)
}
