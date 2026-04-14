package models

import (
	"time"
)

type SubflowState struct {
	ID                    uint      `gorm:"column:id;primaryKey" json:"id"`
	Name                  string    `gorm:"column:name;type:text;not null" json:"name"`
	Description           string    `gorm:"column:description;type:text" json:"description,omitempty"`
	PreviousState         *int      `gorm:"column:previous_state;type:int4" json:"previous_state,omitempty"`
	NextState             *int      `gorm:"column:next_state;type:int4" json:"next_state,omitempty"`
	Subflow               string    `gorm:"column:subflow;type:text" json:"subflow"`
	Status                string    `gorm:"column:status;type:char(1);default:'A';not null" json:"status"`
	UserCreated           string    `gorm:"column:user_created;type:varchar(50)" json:"user_created,omitempty"`
	DateCreated           time.Time `gorm:"column:date_created;type:timestamptz;default:CURRENT_TIMESTAMP;not null" json:"date_created"`
	UserUpdated           string    `gorm:"column:user_updated;type:varchar(50)" json:"user_updated,omitempty"`
	DateUpdated           time.Time `gorm:"column:date_updated;type:timestamptz;default:CURRENT_TIMESTAMP;not null" json:"date_updated"`
	NextTransitionType    string    `gorm:"column:next_transition_type;type:text" json:"next_transition_type"` // N: Normal, F: Final, I: Inicial
	PreviusTransitionType string    `gorm:"column:previous_transition_type;type:text" json:"previous_transition_type"`

	// Relaciones con el mismo modelo (referencias recursivas)
	PreviousStateObj *SubflowState `gorm:"foreignKey:PreviousState;references:id" json:"previous_state_obj,omitempty"`
	NextStateObj     *SubflowState `gorm:"foreignKey:NextState;references:id" json:"next_state_obj,omitempty"`
}

func (SubflowState) TableName() string {
	return "subflow_states"
}
