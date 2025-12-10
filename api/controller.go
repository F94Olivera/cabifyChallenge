package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"gitlab-hiring.cabify.tech/cabify/interviewing/car-pooling-challenge-go/service"
	"gitlab-hiring.cabify.tech/cabify/interviewing/car-pooling-challenge-go/service/model"
)

type Controller struct {
	service CarPoolService
	engine  *gin.Engine
}

type CarPoolService interface {
	ResetCars([]*model.Car) error
	NewJourney(*model.Journey) error
	Dropoff(uint) (*model.Car, error)
	Locate(uint) (*model.Car, error)
}

func NewController(service CarPoolService) *Controller {
	c := &Controller{
		service: service,
		engine:  gin.New(),
	}
	c.engine.GET("/status", c.status)
	c.engine.PUT("/cars", c.cars)
	c.engine.POST("/journey", c.journey)
	c.engine.POST("/dropoff", c.dropoff)
	c.engine.POST("/locate", c.locate)
	return c
}

func (c *Controller) Run() {
	c.engine.Run("0.0.0.0:8080")
}

func (c *Controller) status(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (c *Controller) cars(ctx *gin.Context) {
	var cars []*model.Car
	if err := ctx.BindJSON(&cars); err != nil {
		ctx.AbortWithStatus(http.StatusBadRequest)
		return
	}

	for _, car := range cars {
		car.AvailableSeats = car.MaxSeats
	}

	if err := c.service.ResetCars(cars); err != nil {
		switch {
		case errors.Is(err, service.ErrDuplicatedID), errors.Is(err, service.ErrInvalidSeats):
			ctx.Status(http.StatusBadRequest)
		default:
			ctx.Status(http.StatusInternalServerError)
		}
		return
	}
	ctx.Status(http.StatusOK)
}

func (c *Controller) journey(ctx *gin.Context) {
	var journey model.Journey
	if err := ctx.BindJSON(&journey); err != nil {
		ctx.AbortWithStatus(http.StatusBadRequest)
		return
	}

	if err := c.service.NewJourney(&journey); err != nil {
		switch {
		case errors.Is(err, service.ErrDuplicatedID), errors.Is(err, service.ErrInvalidPassengers):
			ctx.Status(http.StatusBadRequest)
		default:
			ctx.Status(http.StatusInternalServerError)
		}
		return
	}

	if journey.AssignedTo == nil {
		ctx.Status(http.StatusAccepted)
		return
	}
	ctx.Status(http.StatusOK)
}

func (c *Controller) dropoff(ctx *gin.Context) {
	var dropoff struct {
		Id uint `form:"ID" binding:"required"`
	}
	if err := ctx.Bind(&dropoff); err != nil {
		ctx.AbortWithStatus(http.StatusBadRequest)
		return
	}

	car, err := c.service.Dropoff(dropoff.Id)
	if errors.Is(err, service.ErrNotFound) {
		ctx.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		ctx.Status(http.StatusInternalServerError)
		return
	}

	if car == nil {
		ctx.Status(http.StatusNoContent)
		return
	}
	ctx.Status(http.StatusOK)
}

func (c *Controller) locate(ctx *gin.Context) {
	var locate struct {
		Id uint `form:"ID" binding:"required"`
	}
	if err := ctx.Bind(&locate); err != nil {
		ctx.AbortWithStatus(http.StatusBadRequest)
		return
	}

	car, err := c.service.Locate(locate.Id)
	if errors.Is(err, service.ErrNotFound) {
		ctx.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		ctx.Status(http.StatusInternalServerError)
		return
	}
	if car == nil {
		ctx.Status(http.StatusNoContent)
		return
	}
	ctx.JSON(http.StatusOK, car)
}
