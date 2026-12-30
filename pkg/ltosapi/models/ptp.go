package models

type PTPv2 struct {
	Instances []PTPInstance `json:"instances"`
}

type PTPInstance struct {
	Instance PTPInstanceID `json:"object-id"`
	Network  *PTPNetwork   `json:"network,omitempty"`
	Global   *PTPGlobal    `json:"global,omitempty"`
}

// PTPInstanceID is parsed from the object ID of raw form "instance0".
type PTPInstanceID uint

func (i *PTPInstanceID) UnmarshalJSON(data []byte) error {
	v, err := parseObjectIDIndex(data, "instance", "PTP instance")
	if err != nil {
		return err
	}

	*i = PTPInstanceID(v)

	return nil
}

type PTPNetwork struct {
	PortLink bool `json:"port-link"`
}

type PTPGlobal struct {
	PortState string `json:"port-state"`
}
