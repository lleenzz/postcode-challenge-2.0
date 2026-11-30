package calc

import "math"

const MaxQuantity = 10000

type Service struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Price      int64  `json:"price_minor"`
	Assumption bool   `json:"is_assumption"`
	Source     string `json:"source"`
	Audience   string `json:"audience,omitempty"`
	AsOf       string `json:"as_of"`
}

type Plan struct {
	Code, Name            string
	Price, ExtraSeatPrice int64
	SeatsIncluded         int
	CategoryLimit         int
	Assumption            bool
	Benefits              []Benefit
}

type Benefit struct {
	Code, Name                  string
	Percent                     int64
	Cap                         *int64
	Count, FreeCalls, AfterFree *int
	Assumption                  bool
}

type Saving struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Amount     int64  `json:"amount_minor"`
	Cap        *int64 `json:"monthly_cap_minor"`
	Count      *int   `json:"monthly_count_limit"`
	Assumption bool   `json:"is_assumption"`
}

type Estimate struct {
	Code       string   `json:"code"`
	Name       string   `json:"name"`
	Price      int64    `json:"price_minor"`
	Net        int64    `json:"net_minor"`
	Total      int64    `json:"total_minor"`
	Payback    *float64 `json:"payback_months"`
	BreakEven  *int     `json:"break_even_batches"`
	Savings    []Saving `json:"bonuses"`
	Assumption bool     `json:"is_assumption"`
}

type Quote struct {
	Plans       []Estimate `json:"plans"`
	Recommended *string    `json:"recommended_plan"`
	Explanation string     `json:"explanation"`
}

func Calculate(catalog []Service, plans []Plan, quantities map[string]int, seats int) Quote {
	result := Quote{Plans: make([]Estimate, 0, len(plans)), Explanation: "При указанном объёме ни один тариф не даёт положительной экономии."}
	var best int64
	for _, plan := range plans {
		price := plan.Price + int64(max(0, seats-plan.SeatsIncluded))*plan.ExtraSeatPrice
		estimate := Estimate{Code: plan.Code, Name: plan.Name, Price: price, Assumption: plan.Assumption, Savings: make([]Saving, 0, len(plan.Benefits))}
		estimate.Total = savings(catalog, plan, quantities, 1, &estimate.Savings)
		estimate.Net = estimate.Total - price
		if estimate.Total > 0 {
			months := float64(price) / float64(estimate.Total)
			if months <= 1 {
				estimate.Payback = &months
			}
		}
		// The threshold scales the entire basket by whole multiples. At MaxQuantity
		// every nonzero line has reached the calculator's supported monthly maximum.
		if savings(catalog, plan, quantities, MaxQuantity, nil) >= price {
			low, high := 1, MaxQuantity
			for low < high {
				mid := low + (high-low)/2
				if savings(catalog, plan, quantities, mid, nil) >= price {
					high = mid
				} else {
					low = mid + 1
				}
			}
			estimate.BreakEven = &low
		}
		result.Plans = append(result.Plans, estimate)
		if estimate.Net > best {
			best = estimate.Net
			code := plan.Code
			result.Recommended = &code
			result.Explanation = "Наибольшая экономия после оплаты подписки — у тарифа «" + plan.Name + "»."
		}
	}
	return result
}

func savings(catalog []Service, plan Plan, quantities map[string]int, batches int, details *[]Saving) int64 {
	var total, eligible int64
	for _, service := range catalog {
		eligible += service.Price * int64(min(MaxQuantity, quantities[service.Code]*batches))
	}
	for _, benefit := range plan.Benefits {
		var amount int64
		if benefit.Code == "cashback_points" {
			amount = eligible * benefit.Percent / 100
		} else {
			for _, service := range catalog {
				if service.Code != benefit.Code {
					continue
				}
				count := min(MaxQuantity, quantities[service.Code]*batches)
				if benefit.Count != nil {
					count = min(count, *benefit.Count)
				}
				amount = discount(service.Price, count, benefit)
			}
		}
		if benefit.Cap != nil {
			amount = min(amount, *benefit.Cap)
		}
		if details != nil {
			*details = append(*details, Saving{benefit.Code, benefit.Name, amount, benefit.Cap, benefit.Count, benefit.Assumption})
		}
		total += amount
	}
	return total
}

func discount(price int64, count int, benefit Benefit) int64 {
	if benefit.FreeCalls == nil || benefit.AfterFree == nil {
		return int64(count) * (price * benefit.Percent / 100)
	}
	free := min(count, *benefit.FreeCalls)
	return int64(free)*(price*benefit.Percent/100) + int64(count-free)*(price*int64(*benefit.AfterFree)/100)
}

type Scenario struct {
	Activation        int64 `json:"activation_bps"`
	AverageCheck      int64 `json:"average_check_minor"`
	Frequency         int64 `json:"monthly_frequency"`
	Churn             int64 `json:"churn_bps"`
	CAC               int64 `json:"cac_minor"`
	Acquiring         int64 `json:"acquiring_bps"`
	CPA               int64 `json:"partner_cpa_minor"`
	PartnerConversion int64 `json:"partner_conversion_bps"`
	AtCap             int64 `json:"at_cap_bps"`
}

type Economics struct {
	Code  string `json:"code"`
	Price int64  `json:"price_minor"`
	Scenario
	AcquiringCost  int64   `json:"acquiring_minor"`
	PartnerRevenue int64   `json:"partner_revenue_minor"`
	BenefitCost    int64   `json:"benefit_cost_minor"`
	Margin         int64   `json:"margin_minor"`
	LTV            int64   `json:"ltv_minor"`
	LTVCAC         float64 `json:"ltv_cac"`
	Assumption     bool    `json:"is_assumption"`
}

func Model(plan Plan, scenario Scenario) Economics {
	row := Economics{Code: plan.Code, Price: plan.Price, Scenario: scenario, Assumption: true}
	row.AcquiringCost = row.Price * scenario.Acquiring / 10000
	row.PartnerRevenue = scenario.CPA * scenario.PartnerConversion / 10000
	for _, bonus := range plan.Benefits {
		frequency := scenario.Frequency
		if bonus.Count != nil {
			frequency = min(frequency, int64(*bonus.Count))
		}
		cost := discount(scenario.AverageCheck, int(frequency), bonus)
		if bonus.Cap != nil {
			cost = (min(cost, *bonus.Cap)*(10000-scenario.AtCap) + *bonus.Cap*scenario.AtCap) / 10000
		}
		row.BenefitCost += cost
	}
	row.BenefitCost = row.BenefitCost * scenario.Activation / 10000
	row.Margin = row.Price - row.AcquiringCost + row.PartnerRevenue - row.BenefitCost
	row.LTV = row.Margin * 10000 / scenario.Churn
	row.LTVCAC = math.Round(float64(row.LTV)/float64(scenario.CAC)*100) / 100
	return row
}
