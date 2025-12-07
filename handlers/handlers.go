package handlers

import (
	"context"
	"errors"
	"log"
	"my-go-fiber/models"
	 "github.com/google/uuid"

)

type GetAllPeopleResponse struct {
	Body []models.Person `json:"body"`
}

type GetPersonByIDResponse struct {
	Body models.Person `json:"body"`
}

type AddPersonRequest struct {
	Name string
}



type AddAPersonResponse struct {
		Body struct {
		Result string `json:"result"`
	}
}

var ALL_PEOPLE []models.Person
func GetAllPeople(ctx context.Context, _ *struct{}) (*GetAllPeopleResponse, error)  {
	

	return &GetAllPeopleResponse{Body: ALL_PEOPLE}, nil	
}


func GetPersonById(ctx context.Context,  params *struct {
	ID string `path:"id"`
}) (*GetPersonByIDResponse, error)  {
	for i := 0; i < len(ALL_PEOPLE); i++ {
		log.Println("checking person", ALL_PEOPLE[i].Name, "with id:", ALL_PEOPLE[i].Id)
		if ALL_PEOPLE[i].Id == params.ID {
			return &GetPersonByIDResponse{Body:  ALL_PEOPLE[i]}, nil
		}
	}
	

	return nil, errors.New("person not found")	
}

func AddAPerson(ctx context.Context, input *struct{ Body AddPersonRequest }) (*AddAPersonResponse, error)  {
	person := models.Person{
		Name:   input.Body.Name,
		Id: uuid.New().String(),
	}
	ALL_PEOPLE = append(ALL_PEOPLE, person)

	// return &RegisterBookResponse{Body: struct {
	// 	ID uint `json:"id"`
	// }{ID: book.ID}}, nil

	return &AddAPersonResponse{ Body: struct {
			Result string `json:"result"`
		}{Result: "Person added successfully"}}, nil

}









