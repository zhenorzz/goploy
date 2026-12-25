// Copyright 2022 The Goploy Authors. All rights reserved.
// Use of this source code is governed by a GPLv3-style
// license that can be found in the LICENSE file.

package server

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt"
	log "github.com/sirupsen/logrus"
	"github.com/zhenorzz/goploy/config"
	"github.com/zhenorzz/goploy/internal/model"
	"github.com/zhenorzz/goploy/internal/server/response"
	"github.com/zhenorzz/goploy/web"
	"io"
	"mime"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

const defaultMaxJSONBodyBytes int64 = 10 << 20

// Router is Route slice and global middlewares
type Router struct {
	routes           map[string]Route
	middlewares      *[]func(gp *Goploy) error // Middlewares run before all Route
	maxJSONBodyBytes int64
}

func NewRouter() *Router {
	router := Router{
		routes:           map[string]Route{},
		middlewares:      new([]func(gp *Goploy) error),
		maxJSONBodyBytes: defaultMaxJSONBodyBytes,
	}

	return &router
}

func (rt *Router) Middleware(middleware func(gp *Goploy) error) {
	*rt.middlewares = append(*rt.middlewares, middleware)
}

func (rt *Router) Register(ra RouteHandler) {
	for _, r := range ra.Handler() {
		if _, exists := rt.routes[r.pattern]; exists {
			panic(fmt.Sprintf("duplicate route pattern: %s", r.pattern))
		}
		rt.routes[r.pattern] = r
	}
}

func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				log.Errorf("panic recovered: method=%s path=%s err=%v\n%s", r.Method, r.URL.Path, rec, debug.Stack())
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				if err := (response.JSON{Code: response.Error, Message: "Internal server error"}).Write(w, r); err != nil {
					log.Error(err.Error())
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func handleCORS(w http.ResponseWriter, r *http.Request) bool {
	if !config.Toml.CORS.Enabled {
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	allowed := ""
	if origin != "" {
		for _, candidate := range strings.Split(config.Toml.CORS.Origins, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "*" && !config.Toml.CORS.Credentials {
				allowed = "*"
				break
			}
			if candidate != "" && candidate != "*" && strings.EqualFold(candidate, origin) {
				allowed = origin
				break
			}
		}
	}
	if allowed != "" {
		w.Header().Set("Access-Control-Allow-Origin", allowed)
		if allowed != "*" {
			w.Header().Add("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", config.Toml.CORS.Headers)
		w.Header().Set("Access-Control-Allow-Methods", config.Toml.CORS.Methods)
		if config.Toml.CORS.Credentials && allowed != "*" {
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func authenticateRequest(r *http.Request) (model.User, bool, Response) {
	apiKey := r.Header.Get(config.ApiKeyHeaderName)
	if apiKey == "" {
		apiKey = r.URL.Query().Get(config.ApiKeyHeaderName)
	}

	unParseToken := ""
	// check token
	goployTokenCookie, err := r.Cookie(config.Toml.Cookie.Name)
	if err != nil {
		unParseToken = r.URL.Query().Get(config.Toml.Cookie.Name)
	} else {
		unParseToken = goployTokenCookie.Value
	}

	var user model.User
	refreshCookie := false
	if unParseToken != "" {
		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(unParseToken, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(config.Toml.JWT.Key), nil
		})

		if err != nil || !token.Valid {
			return user, false, response.JSON{Code: response.LoginExpired, Message: "Login expired"}
		}

		userIDFloat, ok := claims["id"].(float64)
		if !ok || userIDFloat <= 0 {
			return user, false, response.JSON{Code: response.LoginExpired, Message: "Invalid token claims"}
		}

		user, err = model.User{ID: int64(userIDFloat)}.GetData()
		if err != nil {
			return user, false, response.JSON{Code: response.Deny, Message: "Get user information error"}
		}
		refreshCookie = true
	} else if apiKey != "" {
		user, err = model.User{ApiKey: apiKey}.GetDataByApiKey()
		if err != nil {
			return user, false, response.JSON{Code: response.Deny, Message: "Get user information using api key error"}
		}
	} else {
		return user, false, response.JSON{Code: response.IllegalRequest, Message: "Illegal request"}
	}

	if user.State != 1 {
		return user, false, response.JSON{Code: response.AccountDisabled, Message: "No available user"}
	}

	return user, refreshCookie, nil
}

func authorizeRequest(r *http.Request, route Route, user model.User) (int64, map[int64]struct{}, Response) {
	namespaceIDRaw := r.Header.Get(config.NamespaceHeaderName)
	if namespaceIDRaw == "" {
		namespaceIDRaw = r.URL.Query().Get(config.NamespaceHeaderName)
	}
	var namespaceID int64
	if namespaceIDRaw != "" {
		_id, err := strconv.ParseInt(namespaceIDRaw, 10, 64)
		if err != nil {
			return 0, nil, response.JSON{Code: response.Deny, Message: "Invalid namespace"}
		}
		namespaceID = _id
	}

	var permissionIDs map[int64]struct{}
	if user.SuperManager == model.SuperManager {
		ids, err := model.Permission{}.GetIDs()
		if err != nil {
			return 0, nil, response.JSON{Code: response.Deny, Message: err.Error()}
		}
		permissionIDs = ids
	} else if namespaceID > 0 {
		namespace, err := model.NamespaceUser{
			NamespaceID: namespaceID,
			UserID:      user.ID,
		}.GetDataByUserNamespace()
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, nil, response.JSON{Code: response.NamespaceInvalid, Message: "No available namespace"}
			}
			return 0, nil, response.JSON{Code: response.Deny, Message: err.Error()}
		}
		permissionIDs = namespace.PermissionIDs
	} else {
		permissionIDs = map[int64]struct{}{}
	}

	if err := route.hasPermission(permissionIDs); err != nil {
		return 0, nil, response.JSON{Code: response.Deny, Message: err.Error()}
	}

	return namespaceID, permissionIDs, nil
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if handleCORS(w, r) {
		return
	}

	// If in production env, serve file in go server,
	// else serve file in npm
	if config.Toml.Env == "production" {
		if "/" == r.URL.Path {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			index, err := web.Dist.Open("dist/index.html")
			if err != nil {
				log.Error(err.Error())
				w.WriteHeader(http.StatusNotFound)
				fmt.Fprint(w, "404")
				return
			}
			defer index.Close()
			contents, err := io.ReadAll(index)
			if err != nil {
				log.Error(err.Error())
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write(contents)
			return
		}
	}

	_, resp := rt.doRequest(w, r)
	if err := resp.Write(w, r); err != nil {
		log.Error(err.Error())
	}
	return
}

func (rt *Router) doRequest(w http.ResponseWriter, r *http.Request) (*Goploy, Response) {
	gp := new(Goploy)
	route, ok := rt.routes[r.URL.Path]
	if !ok {
		return gp, response.JSON{Code: response.Deny, Message: "No such method"}
	}
	if route.method != r.Method {
		return gp, response.JSON{Code: response.IllegalRequest, Message: "Invalid request method"}
	}

	if !route.white {
		user, refreshCookie, errResp := authenticateRequest(r)
		if errResp != nil {
			return gp, errResp
		}
		gp.UserInfo = user

		namespaceID, permissionIDs, errResp := authorizeRequest(r, route, gp.UserInfo)
		if errResp != nil {
			return gp, errResp
		}
		gp.Namespace.ID = namespaceID
		gp.Namespace.PermissionIDs = permissionIDs

		if refreshCookie {
			goployTokenStr, err := gp.UserInfo.CreateToken()
			if err == nil {
				// update jwt time
				cookie := BuildAuthCookie(r, goployTokenStr)
				http.SetCookie(w, &cookie)
			}
		}
	}
	gp.RequestTime = time.Now()
	gp.Request = r
	gp.ResponseWriter = w
	gp.URLQuery = r.URL.Query()

	// save the body request data because io.ReadAll will clear the requestBody
	if r.Body != nil && hasContentType(r, "application/json") {
		limit := rt.maxJSONBodyBytes
		if limit <= 0 {
			limit = defaultMaxJSONBodyBytes
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				return gp, response.JSON{Code: response.IllegalParam, Message: "Request body too large"}
			}
			return gp, response.JSON{Code: response.IllegalRequest, Message: "Read request body error"}
		}
		gp.Body = body
	}

	// common middlewares
	for _, middleware := range *rt.middlewares {
		err := middleware(gp)
		if err != nil {
			return gp, response.JSON{Code: response.Error, Message: err.Error()}
		}
	}

	// route middlewares
	for _, middleware := range route.middlewares {
		if err := middleware(gp); err != nil {
			return gp, response.JSON{Code: response.Error, Message: err.Error()}
		}
	}

	resp := route.callback(gp)

	if route.logFunc != nil {
		route.logFunc(gp, resp)
	}

	return gp, resp
}

func BuildAuthCookie(r *http.Request, token string) http.Cookie {
	return http.Cookie{
		Name:     config.Toml.Cookie.Name,
		Value:    token,
		Path:     "/",
		MaxAge:   config.Toml.Cookie.Expire,
		HttpOnly: true,
		Secure:   r != nil && r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	}
}

func hasContentType(r *http.Request, mimetype string) bool {
	contentType := r.Header.Get("Content-type")
	if contentType == "" {
		return false
	}
	for _, v := range strings.Split(contentType, ",") {
		t, _, err := mime.ParseMediaType(v)
		if err != nil {
			break
		}
		if t == mimetype {
			return true
		}
	}
	return false
}
