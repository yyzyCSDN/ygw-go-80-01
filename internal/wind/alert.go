package wind

type AlertLevel string

const (
	AlertNormal   AlertLevel = "normal"
	AlertCaution  AlertLevel = "caution"
	AlertCritical AlertLevel = "critical"
)

func (s *Service) AlertLevel() AlertLevel {
	speed := s.Speed()
	threshold := s.Threshold()
	if speed >= threshold {
		return AlertCritical
	}
	if speed >= threshold*0.8 {
		return AlertCaution
	}
	return AlertNormal
}
