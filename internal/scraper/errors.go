package scraper

import "errors"

var (
	ErrCarsLessThanPassed = errors.New("available cars on site less than passed by user")
	ErrFailedParseURL     = errors.New("fail to parse url")
	ErrInvalidParameters  = errors.New("invalid parameters")
	ErrNoCars             = errors.New("no cars")
)
