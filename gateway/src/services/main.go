package services

import (
	"amarolio-gateway/src/customerrors"
	"amarolio-gateway/src/dto"
	"encoding/json"
	"errors"
	"net/url"

	"github.com/valyala/fasthttp"
)

func Call[T any](host string, port string, path string, method string, successStatus int, body []byte, queries map[string]string, headers map[string]string) (*dto.ServerResponse[T], error) {
	req := fasthttp.AcquireRequest()
	defer fasthttp.ReleaseRequest(req)
	req.Header.SetMethod(method)
	if body != nil {
		req.Header.SetContentType("application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	requestURL := host + ":" + port + path
	if len(queries) > 0 {
		q := url.Values{}
		for k, v := range queries {
			q.Set(k, v)
		}
		requestURL += "?" + q.Encode()
	}
	req.SetRequestURI(requestURL)
	if body != nil {
		req.SetBody(body)
	}

	res := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseResponse(res)

	if err := fasthttp.Do(req, res); err != nil {
		return nil, customerrors.NewError(
			"something went wrong",
			err,
			customerrors.CommonErr,
		)
	}

	if res.StatusCode() != successStatus {
		resBody := new(dto.ServerResponse[dto.ErrorResponse])
		if err := json.Unmarshal(res.Body(), resBody); err != nil {
			return nil, customerrors.NewError(
				"something went wrong",
				err,
				customerrors.CommonErr,
			)
		}
		return nil, customerrors.NewError(
			resBody.Data.Detail,
			errors.New(resBody.Data.Detail),
			resBody.Data.ErrorCode,
		)
	}
	resBody := new(dto.ServerResponse[T])
	if err := json.Unmarshal(res.Body(), resBody); err != nil {
		return nil, customerrors.NewError(
			"something went wrong",
			err,
			customerrors.CommonErr,
		)
	}
	return resBody, nil
}
