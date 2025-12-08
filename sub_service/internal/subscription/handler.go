package subscription

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	repo *Repository
}

func NewHandler(r *Repository) *Handler {
	return &Handler{repo: r}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	group := r.Group("/subscriptions")

	group.POST("/", h.Create)
	group.GET("/:id", h.GetByID)
	group.PUT("/:id", h.Update)
	group.DELETE("/:id", h.Delete)
	group.GET("/", h.List)
	group.GET("/total", h.Total)
}

// Create Subscription
// @Summary Create subscription
// @Description Creates a new subscription
// @Tags Subscriptions
// @Accept  json
// @Produce  json
// @Param subscription body subscription.CreateSubscriptionDTO true "Subscription"
// @Success 201 {object} subscription.Subscription
// @Failure 400 {object} map[string]string
// @Router /subscriptions/ [post]
func (h *Handler) Create(c *gin.Context) {
	var dto CreateSubscriptionDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, err := ParseDate(dto.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date"})
		return
	}

	var endDatePtr *time.Time
	if dto.EndDate != "" {
		end, err := ParseDate(dto.EndDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date"})
			return
		}
		endDatePtr = &end
	}
	
	s := &Subscription{
		ID:          uuid.New(),
		ServiceName: dto.ServiceName,
		Price:       dto.Price,
		UserID:      uuid.MustParse(dto.UserID),
		StartDate:   startDate,
		EndDate:     endDatePtr,
	}

	err = h.repo.Create(context.Background(), s)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, s)
}

// Get Subscription by ID
// @Summary Get subscription
// @Description Returns subscription by ID
// @Tags Subscriptions
// @Produce  json
// @Param id path string true "Subscription ID"
// @Success 200 {object} subscription.Subscription
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid uuid"})
		return
	}

	s, err := h.repo.Get(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	c.JSON(http.StatusOK, s)
}

// Update Subscription
// @Summary Update subscription
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param subscription body subscription.UpdateSubscriptionDTO true "Subscription"
// @Success 200 {object} subscription.Subscription
// @Router /subscriptions/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid uuid"})
		return
	}

	var dto UpdateSubscriptionDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	s, err := h.repo.Get(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	if dto.ServiceName != "" {
		s.ServiceName = dto.ServiceName
	}
	if dto.Price != 0 {
		s.Price = dto.Price
	}
	if dto.UserID != "" {
		uid, err := uuid.Parse(dto.UserID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
			return
		}
		s.UserID = uid
	}
	if dto.StartDate != "" {
		d, err := ParseDate(dto.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date"})
			return
		}
		s.StartDate = d
	}
	if dto.EndDate != "" {
		d, err := ParseDate(dto.EndDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date"})
			return
		}
		s.EndDate = &d
	}

	err = h.repo.Update(context.Background(), s)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, s)
}

// Delete Subscription
// @Summary Delete subscription
// @Tags Subscriptions
// @Param id path string true "Subscription ID"
// @Success 200 {object} map[string]string
// @Router /subscriptions/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid uuid"})
		return
	}
	err = h.repo.Delete(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// List Subscriptions
// @Summary List subscriptions
// @Tags Subscriptions
// @Produce json
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service Name"
// @Success 200 {array} subscription.Subscription
// @Router /subscriptions/ [get]
func (h *Handler) List(c *gin.Context) {
	userID := c.Query("user_id")
	serviceName := c.Query("service_name")

	items, err := h.repo.List(context.Background(), userID, serviceName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, items)
}

// Total subscription cost
// @Summary Calculate total cost for period
// @Tags Subscriptions
// @Produce json
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service Name"
// @Param from query string true "From (MM-YYYY)"
// @Param to query string true "To (MM-YYYY)"
// @Success 200 {object} map[string]int
// @Router /subscriptions/total [get]
func (h *Handler) Total(c *gin.Context) {
	userID := c.Query("user_id")
	serviceName := c.Query("service_name")
	fromStr := c.Query("from")
	toStr := c.Query("to")

	if fromStr == "" || toStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "from and to required"})
		return
	}

	from, err := ParseDate(fromStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from"})
		return
	}
	
	to, err := ParseDate(toStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid to"})
		return
	}
	
	total, err := h.repo.Total(context.Background(), userID, serviceName, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"total": total})
}
