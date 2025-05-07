package firebase

import (
	"firebase_bot/internal/conf"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type AnalyticsOptions struct {
	UserId          string
	ClientID        string
	SessionID       string
	SessionNumber   int
	UserLanguage    string
	AppName         string
	AppVersion      string
	DocTitle        string
	DocLocation     string
	ScreenRes       string
	IsReturningUser bool
	Origin          string
	MaxCacheTime    int
	Debug           bool
	Headers         map[string]string
	CustomArgs      map[string]string
	LogURL          bool
}

type Analytics struct {
	URL        string
	Enabled    bool
	Config     *conf.AnalyticsConfig
	Options    *AnalyticsOptions
	SequenceNr int
	LastTime   int64
	Mu         sync.Mutex
	UserID     string
	UserProps  map[string]interface{}
	EventQueue []map[string]interface{}
}

func NewFirebaseAnalytics(config *conf.AnalyticsConfig, opts *AnalyticsOptions) (*Analytics, error) {

	if opts.ClientID == "" {
		return nil, fmt.Errorf("ClientID is required")
	}
	if config.MeasurementID == "" {
		return nil, fmt.Errorf("MeasurementID is required")
	}

	if opts.MaxCacheTime == 0 {
		opts.MaxCacheTime = 5000
	}
	opts.Origin = "firebase"
	return &Analytics{
		URL:        "https://www.google-analytics.com/g/collect",
		Enabled:    true,
		Config:     config,
		Options:    opts,
		SequenceNr: 1,
		EventQueue: make([]map[string]interface{}, 0),
	}, nil
}

func (fa *Analytics) LogEvent(name string, params map[string]interface{}) error {
	if !fa.Enabled {
		return nil
	}

	event, err := fa.parseEvent(name, params)
	if err != nil {
		return err
	}
	if fa.Options.Debug {
		fmt.Printf("Analytics event: %s, params: %+v\n", name, params)
	}
	return fa.sendEvent(event)
}

func (fa *Analytics) sendEvent(event map[string]interface{}) error {
	fa.Mu.Lock()
	defer fa.Mu.Unlock()

	fa.LastTime = time.Now().UnixMilli()
	args := map[string]string{
		"v":   "2",
		"tid": fa.Config.MeasurementID,
		"cid": fa.Options.ClientID,
		"sid": fa.Options.SessionID,
		"_s":  strconv.Itoa(fa.SequenceNr),
		"seg": "1",
	}

	if fa.Options.Debug {
		args["_dbg"] = "1"
	}

	fa.SequenceNr++
	// Merge event
	for k, v := range event {
		args[k] = fmt.Sprint(v)
	}

	if fa.Options.SessionNumber > 0 {
		args["sct"] = strconv.Itoa(fa.Options.SessionNumber)
	}
	if fa.Options.UserLanguage != "" {
		args["ul"] = fa.Options.UserLanguage
	}
	if fa.Options.AppName != "" {
		args["an"] = fa.Options.AppName
	}
	if fa.Options.AppVersion != "" {
		args["av"] = fa.Options.AppVersion
	}
	if fa.Options.DocTitle != "" {
		args["dt"] = fa.Options.DocTitle
	}
	if fa.Options.DocLocation != "" {
		args["dl"] = fa.Options.DocLocation
	}
	if fa.Options.ScreenRes != "" {
		args["sr"] = fa.Options.ScreenRes
	}
	if fa.SequenceNr == 2 {
		args["_ss"] = "1"
		if !fa.Options.IsReturningUser {
			args["_fv"] = "1"
		}
	}

	for k, v := range fa.Options.CustomArgs {
		args[k] = v
	}

	u := fmt.Sprintf("%s?%s", fa.URL, encodeQueryArgs(args))
	if fa.Options.LogURL {
		fmt.Println(u)
	}
	req, _ := http.NewRequest("POST", u, strings.NewReader(""))
	for k, v := range fa.Options.Headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("cache-control", "no-cache")
	req.Header.Set("Content-Type", "text/plain;charset=UTF-8")

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (fa *Analytics) parseEvent(name string, params map[string]interface{}) (map[string]interface{}, error) {
	if !fa.isValidName(name, 40) {
		return nil, fmt.Errorf("invalid event name: %s", name)
	}
	m := map[string]interface{}{
		"en":        name,
		"_et":       time.Now().UnixMilli(),
		"ep.origin": fa.Options.Origin,
	}
	for k, v := range params {
		if k == "items" {
			if items, ok := v.([]map[string]interface{}); ok {
				for index, item := range items {
					var fields []string
					customCount := 0
					for ik, iv := range item {
						if shortKey, ok := shortEventItemParams[ik]; ok {
							fields = append(fields, shortKey+fmt.Sprint(iv))
						} else {
							fields = append(fields, fmt.Sprintf("k%d%s", customCount, ik))
							fields = append(fields, fmt.Sprintf("v%d%v", customCount, iv))
							customCount++
						}
					}
					m[fmt.Sprintf("pr%d", index+1)] = strings.Join(fields, "~")
				}
			}
			continue
		}

		paramKey := shortEventItemParams[k]
		if paramKey == "" {
			switch v.(type) {
			case int, int32, int64, float64:
				paramKey = "epn." + k
			default:
				paramKey = "ep." + k
			}
			//paramKey = k
		}
		m[paramKey] = v
	}
	return m, nil
}

func (fa *Analytics) isValidName(name string, maxLength int) bool {
	if name == "" || len(name) > maxLength {
		return false
	}
	if strings.HasPrefix(name, "firebase_") || strings.HasPrefix(name, "google_") || strings.HasPrefix(name, "ga_") {
		return false
	}
	matched, _ := regexp.MatchString(`^[A-Za-z][A-Za-z_\d]*$`, name)
	return matched
}

func encodeQueryArgs(args map[string]string) string {
	q := url.Values{}
	for k, v := range args {
		q.Set(k, v)
	}
	return q.Encode()
}

var shortEventItemParams = map[string]string{
	"id":            "id",
	"name":          "nm",
	"brand":         "br",
	"category":      "ca",
	"coupon":        "cp",
	"list":          "ln",
	"list_name":     "ln",
	"list_position": "lp",
	"price":         "pr",
	"location_id":   "lo",
	"quantity":      "qt",
	"variant":       "va",
	"affiliation":   "af",
	"discount":      "ds",
	"dl":            "dl",
	"dt":            "dt",
	"cu":            "cu",
}
