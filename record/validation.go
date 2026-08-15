package record

import "errors"

var ErrInvalid = errors.New("invalid dnscache value")

func Validate(e DNSRecord) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority < 0 { return ErrInvalid }
	return nil
}
