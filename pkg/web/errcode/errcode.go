package errcode

import "strconv"

type ErrCode struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e ErrCode) String() string { return strconv.Itoa(e.Code) + " : " + e.Msg }

func (e ErrCode) Response() (int, ErrCode) {
	return e.Code / 100, e
}

func (e ErrCode) WithMsg(msg string) (int, ErrCode) {
	return e.Code / 100, ErrCode{
		e.Code,
		msg,
	}
}
