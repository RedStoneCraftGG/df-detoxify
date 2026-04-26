package listener

type DetectResponse struct {
	Toxicity       float64 `json:"toxicity"`
	SevereToxicity float64 `json:"severe_toxicity"`
	Obscene        float64 `json:"obscene"`
	Threat         float64 `json:"threat"`
	Insult         float64 `json:"insult"`
	IdentityAttack float64 `json:"identity_attack"`
}

type ThresholdConfig struct {
	Toxicity       float64 `toml:"Toxicity"`
	SevereToxicity float64 `toml:"SevereToxicity"`
	Obscene        float64 `toml:"Obscene"`
	Threat         float64 `toml:"Threat"`
	Insult         float64 `toml:"Insult"`
	IdentityAttack float64 `toml:"IdentityAttack"`
}

func DefaultThresholdConfig() ThresholdConfig {
	return ThresholdConfig{
		Toxicity:       0.5,
		SevereToxicity: 0.4,
		Obscene:        0.5,
		Threat:         0.4,
		Insult:         0.4,
		IdentityAttack: 0.3,
	}
}

func (c *ThresholdConfig) ApplyDefaults() {
	def := DefaultThresholdConfig()
	if c.Toxicity == 0 {
		c.Toxicity = def.Toxicity
	}
	if c.SevereToxicity == 0 {
		c.SevereToxicity = def.SevereToxicity
	}
	if c.Obscene == 0 {
		c.Obscene = def.Obscene
	}
	if c.Threat == 0 {
		c.Threat = def.Threat
	}
	if c.Insult == 0 {
		c.Insult = def.Insult
	}
	if c.IdentityAttack == 0 {
		c.IdentityAttack = def.IdentityAttack
	}
}

func (c ThresholdConfig) TriggerCategory(result DetectResponse) (category string, score float64, threshold float64, blocked bool) {
	if result.Threat >= c.Threat {
		return "threat", result.Threat, c.Threat, true
	}

	if result.IdentityAttack >= c.IdentityAttack {
		return "identity attack", result.IdentityAttack, c.IdentityAttack, true
	}

	if result.SevereToxicity >= c.SevereToxicity {
		return "severe toxicity", result.SevereToxicity, c.SevereToxicity, true
	}

	if result.Toxicity >= c.Toxicity {
		return "toxicity", result.Toxicity, c.Toxicity, true
	}

	if result.Insult >= c.Insult {
		return "insult", result.Insult, c.Insult, true
	}

	if result.Obscene >= c.Obscene {
		return "obscene", result.Obscene, c.Obscene, true
	}
	return "", 0, 0, false
}
