package entity

import (
	"bytes"
	"text/template"
	"time"

	"github.com/google/uuid"
	"github.com/microservice-project/notification-service/internal/domain/valueobject"
)

type Template struct {
	ID        uuid.UUID           `gorm:"type:uuid;primaryKey"`
	Name      string              `gorm:"type:varchar(100);uniqueIndex;not null"`
	Channel   valueobject.Channel `gorm:"type:varchar(10);not null"`
	Subject   string              `gorm:"type:varchar(255);not null"`
	Body      string              `gorm:"type:text;not null"`
	IsActive  bool                `gorm:"type:boolean;default:true"`
	CreatedAt time.Time           `gorm:"type:timestamptz;not null"`
	UpdatedAt time.Time           `gorm:"type:timestamptz;not null"`
}

func (Template) TableName() string {
	return "notification_templates"
}

func NewTemplate(name string, channel valueobject.Channel, subject, body string) *Template {
	now := time.Now()
	return &Template{
		ID:        uuid.New(),
		Name:      name,
		Channel:   channel,
		Subject:   subject,
		Body:      body,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (t *Template) Render(data map[string]interface{}) (subject string, body string, err error) {
	subjectTmpl, err := template.New("subject").Parse(t.Subject)
	if err != nil {
		return "", "", err
	}
	var subjectBuf bytes.Buffer
	if err := subjectTmpl.Execute(&subjectBuf, data); err != nil {
		return "", "", err
	}

	bodyTmpl, err := template.New("body").Parse(t.Body)
	if err != nil {
		return "", "", err
	}
	var bodyBuf bytes.Buffer
	if err := bodyTmpl.Execute(&bodyBuf, data); err != nil {
		return "", "", err
	}

	return subjectBuf.String(), bodyBuf.String(), nil
}

func (t *Template) Deactivate() {
	t.IsActive = false
	t.UpdatedAt = time.Now()
}
