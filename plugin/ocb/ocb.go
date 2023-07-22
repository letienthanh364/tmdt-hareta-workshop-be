package ocb

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/leductoan3082004/go-sdk/appCommon"
	"hareta/common"
	"hareta/components/asyncjob"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"
)

const (
	urlLogin           = "https://omni.ocb.com.vn/frontend-web/app/j_spring_security_check"
	urlListTransaction = "https://omni.ocb.com.vn/frontend-web/api/transaction/get/search_history.json"
)

type ocbBanking struct {
	username string
	password string
	token    string
}

func NewOcbBanking(username, password string) *ocbBanking {
	return &ocbBanking{password: password, username: password, token: "0000mc3RBvpi5R_pzNlsp_Svezy:1c923dec9"}
}

func (s *ocbBanking) LoginFirst(ctx context.Context) error {
	fmt.Println("first login")
	formData := url.Values{
		"j_username": {s.username},
		"password":   {s.password},
		"step":       {"1to2"},
	}
	formDataStr := formData.Encode()
	req, err := http.NewRequest("POST", urlLogin, bytes.NewBufferString(formDataStr))
	if err != nil {
		return common.ErrInternal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{}
	_, err = client.Do(req)
	if err != nil {
		return common.ErrInternal(err)
	}
	return nil
}
func (s *ocbBanking) LoginSecond(ctx context.Context) error {
	fmt.Println("second login")

	formData := url.Values{
		"j_username": {s.username},
		"password":   {s.password},
		"step":       {"2"},
	}
	formDataStr := formData.Encode()
	req, err := http.NewRequest("POST", urlLogin, bytes.NewBufferString(formDataStr))
	if err != nil {
		return common.ErrInternal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{}
	body, err := client.Do(req)
	if err != nil {
		return common.ErrInternal(err)
	}

	defer body.Body.Close()
	cookies := body.Cookies()
	fmt.Println("check points")
	for i := range cookies {
		fmt.Println(cookies[i].Name, cookies[i].Value)
		if cookies[i].Name == "JSESSIONID" {
			fmt.Println(cookies[i].Value)
			s.token = cookies[i].Value
			return nil
		}
	}
	return errors.New("cannot get cookie JSESSIONID")
}
func (s *ocbBanking) Login(ctx context.Context) error {
	hdl := func() func(ctx context.Context) error {
		return func(ctx context.Context) error {
			fmt.Println("Login")
			if err := s.LoginFirst(ctx); err != nil {
				return err
			}
			return s.LoginSecond(ctx)
		}
	}

	job := asyncjob.NewJob(hdl())
	if err := job.ExecuteWithRetry(ctx); err != nil {
		return err
	}
	return nil
}
func (s *ocbBanking) List(ctx context.Context) error {
	today := time.Now()
	yesterday := time.Now().Add(-time.Hour * 24 * 5)

	todayFormat := today.Format("2006-01-02")
	yesterdayFormat := yesterday.Format("2006-01-02")
	fmt.Println(yesterdayFormat, todayFormat)

	params := map[string]string{
		"accountId":           "1848489", // hard id
		"dateFrom":            yesterdayFormat,
		"dateTo":              todayFormat,
		"operationAmountFrom": "0",
		"operationAmountTo":   "100000000000",
		"pageNumber":          "1",
		"pageSize":            "100",
	}

	// Build the query string with the parameters
	queryString := "?"
	for key, value := range params {
		queryString += key + "=" + value + "&"
	}
	queryString = queryString[:len(queryString)-1]

	req, err := http.NewRequest("GET", urlListTransaction+queryString, nil)
	req.Header.Set("Cookie", "JSESSIONID="+s.token)
	req.Header.Set("User-Agent", "PostmanRuntime/7.32.2")
	fmt.Println(urlListTransaction + queryString)
	if err != nil {
		return appCommon.ErrInternal(err)
	}
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	response, err := client.Do(req)
	if err != nil {
		return common.ErrInternal(err)
	}

	defer response.Body.Close()
	body, err := ioutil.ReadAll(response.Body)
	fmt.Println("CAC")
	fmt.Println(string(body))
	return nil
}
