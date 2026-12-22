package demo

import (
	"fmt"
	"time"

	"jongme/app/model"
)

type seedDB interface {
	GetPageByID(id string) (*model.Page, error)
	CreatePage(page *model.Page) (*model.Page, error)
	CreateService(service *model.Service) (*model.Service, error)
	CreateBooking(booking *model.Booking) (*model.Booking, error)
}

// Seed creates the demo page, its services and a few bookings. It does nothing
// if the demo page already exists, so restarts keep whatever the demo changed.
func Seed(db seedDB) error {
	if page, _ := db.GetPageByID(PageID); page != nil {
		return nil
	}

	page := model.Page{
		PageID:      PageID,
		Name:        PageName,
		AccessToken: PageToken,
		StartTime:   "09:00:00",
		EndTime:     "18:00:00",
		IsActive:    true,
		IsBreak:     true,
		BreakStart:  "12:00:00",
		BreakEnd:    "13:00:00",
		Mon:         true, Tue: true, Wed: true, Thu: true, Fri: true, Sat: true,
		UpdatedOn: time.Now(),
	}
	if _, err := db.CreatePage(page.New()); err != nil {
		return fmt.Errorf("seed page: %w", err)
	}

	services := []model.Service{
		{Name: "ตัดผม (Haircut)", UnitType: "ที่นั่ง", UnitQuantity: 3, MinimumTimeLength: 60},
		{Name: "สระไดร์ (Wash & blow-dry)", UnitType: "ที่นั่ง", UnitQuantity: 2, MinimumTimeLength: 30},
		{Name: "ทำสีผม (Hair colour)", UnitType: "ที่นั่ง", UnitQuantity: 1, MinimumTimeLength: 120},
	}
	var created []*model.Service
	for _, s := range services {
		s.PageID = PageID
		s.IsActive = true
		svc, err := db.CreateService(s.New())
		if err != nil {
			return fmt.Errorf("seed service %q: %w", s.Name, err)
		}
		created = append(created, svc)
	}

	tomorrow := time.Now().AddDate(0, 0, 1)
	bookings := []model.Booking{
		{ServiceID: created[0].ID.Hex(), Name: created[0].Name, UserID: "demo-guest-1", Username: "สมชาย", Phone: "0812345678", Time: "10:00:00", Status: 1},
		{ServiceID: created[1].ID.Hex(), Name: created[1].Name, UserID: "demo-guest-2", Username: "Alice", Phone: "0898765432", Time: "13:30:00", Status: 0},
	}
	for _, b := range bookings {
		b.PageID = PageID
		b.Year = fmt.Sprintf("%d", tomorrow.Year())
		b.Month = fmt.Sprintf("%02d", int(tomorrow.Month()))
		b.Day = fmt.Sprintf("%02d", tomorrow.Day())
		if _, err := db.CreateBooking(b.New()); err != nil {
			return fmt.Errorf("seed booking: %w", err)
		}
	}
	return nil
}
