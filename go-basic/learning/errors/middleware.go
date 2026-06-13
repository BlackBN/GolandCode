// middleware/error_handler.go
package errors

// func ErrorHandler(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		defer func() {
// 			if err := recover(); err != nil {
// 				handleError(w, r, WrapInternal(fmt.Errorf("%v", err), "panic recovered"))
// 			}
// 		}()

// 		next.ServeHTTP(w, r)
// 	})
// }

// func handleError(w http.ResponseWriter, r *http.Request, err error) {
// 	logError(r, err)

// 	var e *Error
// 	if !errors.As(err, &e) {
// 		e = errors.WrapInternal(err, "unexpected error").(*errors.Error)
// 	}

// 	status := errorTypeToStatus(e.Type)
// 	resp := map[string]interface{}{
// 		"error":   e.Message,
// 		"code":    int(e.Type),
// 		"request": r.URL.Path,
// 	}

// 	if r.URL.Query().Get("debug") == "true" {
// 		resp["details"] = err.Error()
// 		resp["stack"] = e.Stack
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(status)
// 	json.NewEncoder(w).Encode(resp)
// }

// func errorTypeToStatus(typ errors.ErrorType) int {
// 	switch typ {
// 	case errors.ErrorTypeInvalidInput:
// 		return http.StatusBadRequest
// 	case errors.ErrorTypeUnauthorized:
// 		return http.StatusUnauthorized
// 	case errors.ErrorTypeNotFound:
// 		return http.StatusNotFound
// 	case errors.ErrorTypeConflict:
// 		return http.StatusConflict
// 	case errors.ErrorTypeTimeout:
// 		return http.StatusRequestTimeout
// 	default:
// 		return http.StatusInternalServerError
// 	}
// }

// func logError(r *http.Request, err error) {
// 	// 结构化日志记录
// 	log.WithFields(log.Fields{
// 		"uri":    r.RequestURI,
// 		"method": r.Method,
// 		"ip":     r.RemoteAddr,
// 		"error":  err.Error(),
// 	}).Error("request failed")
// }
