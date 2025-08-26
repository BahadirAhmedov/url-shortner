package sl

import "log/slog"

func Err(err error) slog.Attr {
	return slog.Attr{
		Key: "error",
		// This means that any type can be considered an error in Go as long as it implements 
		// the Error() method, which must return a string representation of the error.
		Value: slog.StringValue(err.Error()),	
	}
}