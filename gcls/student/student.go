package student

import (
	"errors"
	"fmt"
)

type Student struct {
	Name  string
	RNo   string
	Cgpa  int
	phone string
}

func New(name string, rno string, cgpa int, phone string) (*Student, error) {
	if len(phone) != 10 {
		return nil, errors.New("phone number is greater than 10")
	}

	return &Student{
		Name:  name,
		RNo:   rno,
		Cgpa:  cgpa,
		phone: phone,
	}, nil
}

func (s Student) Disp() {
	fmt.Printf("Name:\t %s\n", s.Name)
	fmt.Printf("RNo:\t %s\n", s.RNo)
	fmt.Printf("Cgpa:\t %d\n", s.Cgpa)
	fmt.Printf("phone:\t %s\n", s.phone)
}

func (s *Student) UpdatePhone(pho string) error {
	if len(pho) != 10 {
		return errors.New("phone number is greater than 10")
	}

	s.phone = pho
	return nil
}
