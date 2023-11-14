package seed

import (
	"nerk-core/src/common/adapters/u_psql"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_bool"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_email"
	"nerk-core/src/common/utility/u_int"
	"nerk-core/src/common/utility/u_password"
	"nerk-core/src/common/utility/u_string"
	"nerk-core/src/common/utility/u_time"
	"nerk-core/src/modules/day/day_table"
	"nerk-core/src/modules/day/day_type"
	"nerk-core/src/modules/duty/duty_table"
	"nerk-core/src/modules/duty/duty_type"
	"nerk-core/src/modules/employee/employee_stater"
	"nerk-core/src/modules/employee/employee_table"
	"nerk-core/src/modules/employee/employee_type"
	"nerk-core/src/modules/event/event_table"
	"nerk-core/src/modules/schedule"
	"nerk-core/src/modules/schedule/schedule_filler"
	"nerk-core/src/modules/schedule/schedule_table"
	"nerk-core/src/modules/schedule/schedule_type"
	"nerk-core/src/modules/school/school_table"
	"nerk-core/src/modules/school/school_type"
	"nerk-core/src/modules/term/term_table"
	"nerk-core/src/modules/term/term_type"
	"nerk-core/src/modules/user/user_role"
	"nerk-core/src/modules/user/user_table"
	"nerk-core/src/modules/user/user_type"
	"time"
)

type Seeder struct {
	Ctx u_ctx.Interface

	IsDemo       bool
	TimeDemoEnds time.Time

	LastUser *user_table.User

	LastSchool   *school_table.School
	LastEmployee *employee_table.Employee
	LastTerm     *term_table.Term

	LastSchedule *schedule_table.Schedule
	DayList      day_table.DayList
	LastDuty     *duty_table.Duty
	LastEvent    *event_table.Event
}

func SeederNew(ctx u_ctx.Interface, isDemo bool) *Seeder {
	return &Seeder{
		Ctx:          ctx,
		IsDemo:       isDemo,
		TimeDemoEnds: time.Now().Add(time.Duration(config.V.DemoDuration) * time.Minute),
	}
}

func (s *Seeder) DeleteAll() {
	u_psql.Exec(s.Ctx, `DELETE FROM events`)
	u_psql.Exec(s.Ctx, `DELETE FROM duties`)
	u_psql.Exec(s.Ctx, `DELETE FROM days`)
	u_psql.Exec(s.Ctx, `DELETE FROM employees`)
	u_psql.Exec(s.Ctx, `DELETE FROM schedules`)
	u_psql.Exec(s.Ctx, `DELETE FROM terms`)
	u_psql.Exec(s.Ctx, `DELETE FROM users`)
	u_psql.Exec(s.Ctx, `DELETE FROM schools`)
}

func (s *Seeder) Schedule(name string) *schedule_table.Schedule {
	schedule := schedule_table.Insert(s.Ctx, schedule_table.Schedule{
		GuidSchool: s.LastSchool.Guid,
		GuidTerm:   s.LastTerm.Guid,
		Details: &schedule_type.Details{
			Name:         u_string.Pointer(name),
			IsDemo:       u_bool.Pointer(s.IsDemo),
			TimeDemoEnds: u_time.Pointer(s.TimeDemoEnds),
		},
	})
	s.DayList = day_table.DayList{}
	s.LastDuty = nil
	s.LastSchedule = schedule.Pointer()
	return s.LastSchedule
}

func (s *Seeder) ScheduleDay(name string) *day_table.Day {
	day := day_table.Insert(s.Ctx, day_table.Day{
		GuidSchool:   s.LastSchool.Guid,
		GuidSchedule: s.LastSchedule.Guid,
		Rank:         day_type.Rank((len(s.DayList) + 1) * 2),
		Details:      &day_type.Details{Name: u_string.Pointer(name)},
	}).Pointer()
	s.DayList.Append(day)
	return day
}

func (s *Seeder) ScheduleDuty(timeStart u_time.HourMinute, timeEnd u_time.HourMinute, minEmployees int, name string) *duty_table.Duty {
	rank := duty_type.Rank(2)
	if s.LastDuty != nil {
		rank = s.LastDuty.Rank + 2
	}
	duty := duty_table.Insert(s.Ctx, duty_table.Duty{
		GuidSchool:   s.LastSchool.Guid,
		GuidSchedule: s.LastSchedule.Guid,
		TimeStart:    timeStart,
		TimeEnd:      timeEnd,
		Rank:         rank,
		Details: &duty_type.Details{
			Name:         u_string.Pointer(name),
			MinEmployees: u_int.Pointer(minEmployees),
		},
	})
	s.LastDuty = duty.Pointer()
	return s.LastDuty
}

func (s *Seeder) ScheduleEmployee(name string, role employee_type.Role, dutyMax u_time.HourMinute) *employee_table.Employee {
	employee := employee_table.Insert(s.Ctx, employee_table.Employee{
		GuidSchool:   s.LastSchool.Guid,
		GuidSchedule: s.LastSchedule.Guid,
		Details: &employee_type.Details{
			Name:        u_string.Pointer(name),
			Role:        role.Pointer(),
			DayList:     s.DayList.GuidList(),
			TimeDutyMax: dutyMax.Pointer(),
		},
	})
	s.LastEmployee = employee.Pointer()
	return s.LastEmployee
}

func (s *Seeder) ScheduleEmployeeStats() {
	employee_stater.StaterNew(s.Ctx, s.LastSchedule.Guid).Execute()
}

func (s *Seeder) ScheduleEvents() {
	schedule.EnsureEvents(s.Ctx, *s.LastSchedule)
}

func (s *Seeder) ScheduleFill() {
	schedule_filler.FillerNew(s.Ctx, *s.LastSchedule).Execute()
}

func (s *Seeder) School(name string) *school_table.School {
	school := school_table.Insert(s.Ctx, school_table.School{
		Details: &school_type.Details{
			Name:         u_string.Pointer(name),
			IsDemo:       u_bool.Pointer(s.IsDemo),
			TimeDemoEnds: u_time.Pointer(s.TimeDemoEnds),
		},
	})
	s.LastSchool = school.Pointer()
	return s.LastSchool
}

func (s *Seeder) SchoolTerm(name string) *term_table.Term {
	term := term_table.Insert(s.Ctx, term_table.Term{
		GuidSchool: s.LastSchool.Guid,
		Details:    &term_type.Details{Name: u_string.Pointer(name)},
	})
	s.LastTerm = term.Pointer()
	return s.LastTerm
}

func (s *Seeder) SchoolUser(name string, email u_email.Email) *user_table.User {
	user := user_table.Insert(s.Ctx, user_table.User{
		GuidSchool: s.LastSchool.Guid.Pointer(),
		Email:      email,
		Password:   u_password.Raw("nerk").Hash().Pointer(),
		Role:       user_role.RoleUser,
		Details: &user_type.Details{
			Name:         u_string.Pointer(name),
			IsDemo:       u_bool.Pointer(s.IsDemo),
			TimeDemoEnds: u_time.Pointer(s.TimeDemoEnds),
		},
	})
	s.LastUser = user.Pointer()
	return s.LastUser
}

func (s *Seeder) UserSuper(name string, email u_email.Email) *user_table.User {
	user := user_table.Insert(s.Ctx, user_table.User{
		Email:    email,
		Password: u_password.Raw("nerk").Hash().Pointer(),
		Role:     user_role.RoleSuper,
		Details:  &user_type.Details{Name: u_string.Pointer(name)},
	})
	s.LastUser = user.Pointer()
	return s.LastUser
}
