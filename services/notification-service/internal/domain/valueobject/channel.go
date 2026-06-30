package valueobject

import (
	"database/sql/driver"
	"fmt"
)

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
	ChannelPush  Channel = "push"
)

func NewChannel(value string) (Channel, error) {
	ch := Channel(value)
	if !ch.IsValid() {
		return "", fmt.Errorf("invalid notification channel: %s (must be email, sms, or push)", value)
	}
	return ch, nil
}

func (c Channel) IsValid() bool {
	switch c {
	case ChannelEmail, ChannelSMS, ChannelPush:
		return true
	default:
		return false
	}
}

func (c Channel) String() string {
	return string(c)
}

func (c Channel) Value() (driver.Value, error) {
	return string(c), nil
}

func (c *Channel) Scan(value interface{}) error {
	if value == nil {
		*c = ""
		return nil
	}
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("cannot scan %T into Channel", value)
	}
	ch, err := NewChannel(str)
	if err != nil {
		return err
	}
	*c = ch
	return nil
}
