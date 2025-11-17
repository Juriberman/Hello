package models

var AllDBModels = []any{
	&User{},
	&Role{},
	&Permission{},
	&UserRole{},

	&Passenger{},
	&PassengerStatus{},

	&Staff{},
	&StaffStatus{},
	&Baggage{},
	&BaggageType{},
	&BaggageStatus{},

	&VehicleType{},
	&VehicleStatus{},
	&Vehicle{},
	&Station{},
	&Route{},
	&Trip{},
	&TripStaff{},
	&Seat{},

	&Promotion{},
	&PromotionUsage{},
	&Payment{},

	&Booking{},
	&BookingSeat{},
	&FeedBack{},
	&FeedbackType{},
}
