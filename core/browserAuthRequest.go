package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type PatRequestData struct {
	Ty   string `json:"ty"`
	Auth string `json:"auth"`
}

// The data structure expected by the first request to the POW endpoint
type PatRequest struct {
	Token string         `json:"token"`
	Data  []PatRequestData `json:"data"`
}

// The data structure returned by the first request to the POW endpoint
type PowChallenge struct {
	Ty   string `json:"ty"`
	Data struct {
		Base   string `json:"base"`
		Hash   string `json:"hash"`
		HMAC   string `json:"hmac"`
		Expires string `json:"expires"`
	} `json:"data"`
}

// The data structure expected by the second request to the POW endpoint
type ChallengeResponse struct {
	Ch  []PowChallenge `json:"ch"`
	Tok string         `json:"tok"`
}

type PowAnswerPayload struct {
	Token string        `json:"token"`
	Data  []interface{} `json:"data"`
}

/* Helper to compute POW answer.
*	This function is given a base string and tries to find the
*	two characters which, when appended to the base string, cause
* the base string's sha256 hash to equal the given target String
*/
func powAnswer(base, targetHex string) string {
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	suffix := make([]byte, 2)
	for i := 0; i < len(charset); i++ {
		for j := 0; j < len(charset); j++ {
			suffix[0] = charset[i]
			suffix[1] = charset[j]
			data := append([]byte(base), suffix...)
			h := sha256.Sum256(data)
			if hex.EncodeToString(h[:]) == targetHex {
				return string(suffix)
			}
		}
	}
	return ""
}

// Checks if cookies are valid and refreshes them if needed
func GetVerifyBrowser(client *http.Client, targetURL string) (*http.Response, error) {
	var outputResp *http.Response
	targetURLParsed, err := url.Parse(targetURL)
	if err != nil {
		return outputResp, fmt.Errorf("error parsing target URL %s: %e", targetURL, err)
	}
	URLBase := fmt.Sprintf("%s://%s/", targetURLParsed.Scheme, targetURLParsed.Host)
	// First, let's check if we already have valid cookies
	cookies := client.Jar.Cookies(targetURLParsed)
	var stCookie, cpCookie *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == "_fs_ch_st_" {
			stCookie = cookie
		} else if cookie.Name == "_fs_ch_cp_" {
			cpCookie = cookie
		}
	}

	// If we don't already have cookies set, try to read them from the config file
	conf := &ConfigHandler{}
	if stCookie == nil || cpCookie == nil {
		err = conf.ReadConfigFiles()
		if err != nil {
			return outputResp, err
		}
		stCookie = &http.Cookie{
			Name: "_fs_ch_st_",
			Value: conf.AuthInfo.POWInitiatorToken,
			Path: URLBase,
		}
		cpCookie = &http.Cookie{
			Name: "_fs_ch_cp_",
			Value: conf.AuthInfo.POWCompleteToken,
			Path: URLBase,
		}
	}

	// If we have both cookies, try to make the request
	if stCookie != nil && cpCookie != nil {
		// Try to make a request with existing cookies
		req, err := http.NewRequest("GET", targetURL, nil)
		if err != nil {
			return outputResp, err
		}
		
		// Add cookies to request
		client.Jar.SetCookies(req.URL, []*http.Cookie{stCookie, cpCookie})
		
		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			body, _ := ioutil.ReadAll(resp.Body)
			resp.Body = io.NopCloser(bytes.NewBuffer(body))
			// Check if this is a valid response (not a challenge page)
			if !strings.Contains(string(body), "Please enable JavaScript to proceed.") {
				return resp, nil
			}
		}
	}
	
	// If we reach here, we need to reverify the browser
	
	// Reuse the original verification logic from browser-verify.go
	baseURL := fmt.Sprintf("%s://%s", targetURLParsed.Scheme, targetURLParsed.Host) // "https://bandcamp.com/"
	initialURL := targetURL
	jar, _ := cookiejar.New(nil)
	newClient := &http.Client{Jar: jar, Timeout: 30 * time.Second}
	
	// 1. Initial request
	resp, err := newClient.Get(initialURL)
	if err != nil {
		return outputResp, fmt.Errorf("GET error: %v", err)
	}
	defer resp.Body.Close()
	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewBuffer(body))
	
	// Grab st cookie from Set-Cookie header
	var newStCookie *http.Cookie
	for _, c := range resp.Cookies() {
		if strings.HasPrefix(c.Name, "_fs_ch_st_") {
			newStCookie = c
			break
		}
	}
	if newStCookie == nil {
		return outputResp, fmt.Errorf("no _fs_ch_st_ cookie found")
	}
	
	// 2. Find script src that loads /_fs-ch-.../script.js?reload=true
	scriptSrc := ""
	// Very simple regex to extract src attribute containing "/_fs-ch-"
	reSrc := regexp.MustCompile(`\/\_fs-ch-[A-Za-z0-9]*\/script\.js\?reload=true`)
	if m := reSrc.FindStringSubmatch(string(body)); len(m) > 0 {
		scriptSrc = m[0]
	} else {
		return outputResp, fmt.Errorf("could not find script src for challenge")
	}
	// Resolve relative URL
	scriptURL, _ := url.Parse(scriptSrc)
	if !scriptURL.IsAbs() {
		base, _ := url.Parse(baseURL)
		scriptURL = base.ResolveReference(scriptURL)
	}
	
	// 3. Fetch the script
	resp2, err := newClient.Get(scriptURL.String())
	if err != nil {
		return outputResp, fmt.Errorf("GET script error: %v", err)
	}
	defer resp2.Body.Close()
	scriptBody, _ := ioutil.ReadAll(resp2.Body)
	resp2.Body = io.NopCloser(bytes.NewBuffer(scriptBody))
	
	// 4. Extract token from init call
	reToken := regexp.MustCompile(`init\(\[.*?\],\s*"([^"]+)"`)
	token := ""
	if m := reToken.FindStringSubmatch(string(scriptBody)); len(m) == 2 {
		token = m[1]
	} else {
		return outputResp, fmt.Errorf("could not extract challenge token")
	}
	
	// 5. Send pat request to fst-post-back
	basePath := strings.TrimSuffix(scriptURL.Path, "/script.js")
	fstURL := scriptURL.Scheme + "://" + scriptURL.Host + basePath + "/fst-post-back"
	patReq := PatRequest{Token: token, Data: []PatRequestData{{Ty: "pat", Auth: ""}}}
	patBody, _ := json.Marshal(patReq)
	reqPat, _ := http.NewRequest("POST", fstURL, bytes.NewReader(patBody))
	reqPat.Header.Set("Content-Type", "application/json")
	respPat, err := newClient.Do(reqPat)
	if err != nil {
		return outputResp, fmt.Errorf("POST pat error: %v", err)
	}
	defer respPat.Body.Close()
	bodyPat, _ := ioutil.ReadAll(respPat.Body)
	respPat.Body = io.NopCloser(bytes.NewBuffer(bodyPat))
	
	if respPat.StatusCode != 200 {
		return outputResp, fmt.Errorf("pat response non-200: %s", respPat.Status)
	}
	
	var chResp ChallengeResponse
	json.NewDecoder(respPat.Body).Decode(&chResp)
	
	// 6. Find pow challenge
	if len(chResp.Ch) == 0 {
		return outputResp, fmt.Errorf("no challenge received")
	}
	powCh := chResp.Ch[0] // assuming first is pow
	
	if len(chResp.Tok) > 0 {
		token = chResp.Tok // Update the token for the POW answer POST request
	}
	
	// 7. Compute answer
	answer := powAnswer(powCh.Data.Base, powCh.Data.Hash)
	if answer == "" {
		return outputResp, fmt.Errorf("could not find pow answer")
	}
	
	// 8. Send answer
	// Build POW answer payload matching cURL request
	// Build POW answer payload using calculated answer and existing clientmetrics
	rawPayloadStr := `{"token":"","data":[{"ty":"pow","base":"","answer":"","hmac":"","expires":""},{"ty":"clientmetrics","webdriver":false,"bot_detection_result":{"bot_detected":false,"bot_kind":null},"browser_metrics":{"client_data":"{\"rtt\":{\"error\":\"BotdError: navigator.connection is undefined\"},\"android\":{\"value\":false},\"browserKind\":{\"value\":\"chrome\"},\"browserEngineKind\":{\"value\":\"chromium\"},\"documentFocus\":{\"value\":false},\"userAgent\":{\"value\":\"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/155.0.0.0 Safari/537.36\"},\"appVersion\":{\"value\":\"5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/155.0.0.0 Safari/537.36\"},\"windowSize\":{\"value\":{\"outerWidth\":1114,\"outerHeight\":1014,\"innerWidth\":1111,\"innerHeight\":1007}},\"pdfViewerEnabled\":{\"value\":true},\"pluginsLength\":{\"value\":7},\"pluginsArray\":{\"value\":true},\"productSub\":{\"value\":\"20030107\"},\"windowExternal\":{\"value\":\"[object External]\"},\"mimeTypesConsistent\":{\"value\":true},\"evalLength\":{\"value\":33},\"webGL\":{\"value\":{\"vendor\":\"WebKit\",\"renderer\":\"WebKit WebGL\"}},\"webDriver\":{\"value\":false},\"languages\":{\"value\":[[\"en-US\"]]},\"documentElementKeys\":{\"value\":[\"lang\"]},\"functionBind\":{\"value\":\"function bind() { [native code] }\"},\"distinctiveProps\":{\"value\":{\"awesomium\":false,\"cef\":false,\"cefsharp\":false,\"coachjs\":false,\"fminer\":false,\"geb\":false,\"nightmarejs\":false,\"phantomas\":false,\"phantomjs\":false,\"playwright\":false,\"rhino\":false,\"selenium\":false,\"webdriverio\":false,\"webdriver\":false,\"headless_chrome\":false}},\"iframeSrcdoc\":{\"value\":{\"hasSelfGet\":false}},\"notificationPermissions\":{\"value\":false}}","error_trace":null},"detector_results":{"detectAppVersion":"","detectDocumentAttributes":"","detectErrorTrace":"","detectEvalLengthInconsistency":"","detectFunctionBind":"","detectLanguagesLengthInconsistency":"","detectNotificationPermissions":"","detectPluginsArray":"","detectPluginsLengthInconsistency":"","detectProcess":"","detectPuppeteerStealth":"","detectUserAgent":"","detectWebDriver":"","detectWebGL":"","detectWindowExternal":"","detectWindowSize":"","detectMimeTypesConsistent":"","detectProductSub":"","detectDistinctiveProperties":""},"v":2}]}`

	var rawPayload struct {
		Token string        `json:"token"`
		Data  []interface{} `json:"data"`
	}
	json.Unmarshal([]byte(rawPayloadStr), &rawPayload)
	// Update pow entry with calculated values
	if len(rawPayload.Data) > 0 {
		if powMap, ok := rawPayload.Data[0].(map[string]interface{}); ok {
			powMap["base"] = powCh.Data.Base
			powMap["answer"] = answer
			powMap["hmac"] = powCh.Data.HMAC
			powMap["expires"] = powCh.Data.Expires
		}
	}
	// Build final payload
	finalPayload := PowAnswerPayload{Token: token, Data: rawPayload.Data}
	powBody, _ := json.Marshal(finalPayload)
	
	reqPow, _ := http.NewRequest("POST", fstURL, bytes.NewReader(powBody))
	// Set headers to match cURL request
	reqPow.Header.Set("accept", "application/json")
	reqPow.Header.Set("accept-language", "en-US,en;q=0.8")
	reqPow.Header.Set("content-type", "application/json")
	reqPow.Header.Set("content-length", fmt.Sprint(len(powBody)))
	reqPow.Header.Set("origin", "https://bandcamp.com")
	reqPow.Header.Set("priority", "u=1, i")
	reqPow.Header.Set("referer", initialURL)
	reqPow.Header.Set("sec-fetch-dest", "empty")
	reqPow.Header.Set("sec-fetch-mode", "cors")
	reqPow.Header.Set("sec-fetch-site", "same-origin")
	reqPow.Header.Set("sec-gpc", "1")
	reqPow.Header.Set("user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/155.0.0.0 Safari/537.36")
	// Cookie header includes the st cookie and cookie_preferences
	reqPow.Header.Set("cookie", fmt.Sprintf("cookie_preferences={\"allow\":[]}"))
	
	respPow, err := newClient.Do(reqPow)
	if err != nil {
		return outputResp, fmt.Errorf("POST pow error: %v", err)
	}
	defer respPow.Body.Close()
	bodyPow, _ := ioutil.ReadAll(respPow.Body)
	respPow.Body = io.NopCloser(bytes.NewBuffer(bodyPow))
	
	// Capture cp cookie
	var newCpCookie *http.Cookie
	for _, c := range respPow.Cookies() {
		if strings.HasPrefix(c.Name, "_fs_ch_cp_") {
			newCpCookie = c
			break
		}
	}
	
	if newCpCookie == nil {
		return outputResp, fmt.Errorf("no _fs_ch_cp_ cookie received")
	}
	
	// 9. Final request with both cookies
	reqFinal, _ := http.NewRequest("GET", initialURL, nil)
	// Ensure jar contains st and cp cookies
	newClient.Jar.SetCookies(reqFinal.URL, []*http.Cookie{newStCookie, newCpCookie})
	outputResp, err = newClient.Do(reqFinal)
	if err != nil {
		return outputResp, fmt.Errorf("final GET error: %v", err)
	}
	
	// Set cookies on original client to persist for subsequent requests
	client.Jar = newClient.Jar
	
	// Write new cookie values to config file
	conf.AuthInfo.SetKey("proof-of-work-initiator-token", newStCookie.Value)
	conf.AuthInfo.SetKey("proof-of-work-complete-token", newCpCookie.Value)
	conf.WriteAuthInfo()

	return outputResp, nil
}
