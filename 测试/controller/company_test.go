package controller

import (
	"encoding/json"
	"io/ioutil"
	"model/model"
	"net/http/httptest"
	"testing"
	"net/http"
)

func TestHandleCompanyCorrect(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet,"/home",nil)
	w :=httptest.NewRecorder()

	handleCompany(w,r)

	result,_:=ioutil.ReadAll(w.Result().Body)

	c:=model.Company{}
	json.Unmarshal(result,&c)

	if c.ID!=123{
		t.Errorf("不等于123")
	}
}