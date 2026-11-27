package calc

type layer1Input struct {
	Visits           int   `json:"priority_visits"`
	Parcels          int   `json:"parcels_for_courier"`
	CourierCallPrice int64 `json:"courier_call_price_kopecks"`
}

func (i layer1Input) valid() bool {
	return i.Visits >= 0 && i.Visits <= MaxQuantity && i.Parcels >= 0 && i.Parcels <= MaxQuantity &&
		i.CourierCallPrice >= 0 && i.CourierCallPrice <= 1_000_000_000
}

type layer1Rules struct {
	fastTrackLimit  *int
	minutesPerVisit int
	parcelsPerCall  int
	source          string
}

type layer1Estimate struct {
	PriorityVisits      int    `json:"priority_visits"`
	VisitMinutes        int    `json:"visit_minutes_saved"`
	EmployeeMinutes     int    `json:"employee_minutes_saved"`
	CourierCallsAvoided int    `json:"courier_calls_avoided"`
	CourierEstimate     int64  `json:"courier_savings_estimate_kopecks"`
	IsAssumption        bool   `json:"is_assumption"`
	Source              string `json:"source"`
}

func estimateLayer1(mode string, input layer1Input, rules layer1Rules) *layer1Estimate {
	if rules.source == "" {
		return nil
	}
	visits := input.Visits
	if rules.fastTrackLimit != nil {
		visits = min(visits, *rules.fastTrackLimit)
	}
	result := &layer1Estimate{PriorityVisits: visits, IsAssumption: true, Source: rules.source}
	minutes := visits * rules.minutesPerVisit
	if mode == "b2b" {
		result.EmployeeMinutes = minutes
	} else {
		result.VisitMinutes = minutes
	}
	if rules.parcelsPerCall > 1 {
		batches := (input.Parcels + rules.parcelsPerCall - 1) / rules.parcelsPerCall
		result.CourierCallsAvoided = input.Parcels - batches
		result.CourierEstimate = int64(result.CourierCallsAvoided) * input.CourierCallPrice
	}
	return result
}
