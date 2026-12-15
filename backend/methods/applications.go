/*
Copyright (C) 2025 Nethesis S.r.l.
SPDX-License-Identifier: AGPL-3.0-or-later
*/

package methods

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/nethesis/my/backend/entities"
	"github.com/nethesis/my/backend/helpers"
	"github.com/nethesis/my/backend/logger"
	"github.com/nethesis/my/backend/models"
	"github.com/nethesis/my/backend/response"
	"github.com/nethesis/my/backend/services/local"
)

// GetApplications handles GET /api/applications - retrieves all applications with pagination
func GetApplications(c *gin.Context) {
	// Get current user context with organization ID
	userID, userOrgID, userOrgRole, _ := helpers.GetUserContextExtended(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Unauthorized("user context required", nil))
		return
	}

	// Parse pagination and sorting parameters
	page, pageSize, sortBy, sortDirection := helpers.GetPaginationAndSortingFromQuery(c)

	// Override default page size for applications
	if c.Query("page_size") == "" {
		pageSize = 50
	}

	// Parse search parameter
	search := c.Query("search")

	// Parse filter parameters (supporting multiple values)
	filterTypes := c.QueryArray("type")
	filterVersions := c.QueryArray("version")
	filterSystemIDs := c.QueryArray("system_id")
	filterOrgIDs := c.QueryArray("organization_id")
	filterStatuses := c.QueryArray("status")

	// include_hierarchy expands each organization_id filter to the org plus its
	// whole subtree (resellers/customers); the applications RBAC scope still
	// applies on top, so the expansion can never widen visibility.
	if c.Query("include_hierarchy") == "true" && len(filterOrgIDs) > 0 {
		expanded, err := local.NewOrganizationService().ExpandOrganizationIDs(filterOrgIDs)
		if err != nil {
			c.JSON(http.StatusInternalServerError, response.InternalServerError("failed to expand organization hierarchy", nil))
			return
		}
		filterOrgIDs = expanded
	}

	filterManagedByOrgIDs, ok := managedByOrganizationIDs(c)
	if !ok {
		return
	}

	certifications, userDomains, ok := applicationListFilters(c)
	if !ok {
		return
	}

	// Create applications service
	appsService := local.NewApplicationsService()

	// Get applications with pagination, search, sorting and filters
	apps, totalCount, err := appsService.GetApplications(
		c.Request.Context(),
		userOrgRole, userOrgID,
		page, pageSize,
		search, sortBy, sortDirection,
		filterTypes, filterVersions, filterSystemIDs, filterOrgIDs, filterManagedByOrgIDs, filterStatuses,
		certifications, userDomains,
	)
	if err != nil {
		logger.Error().
			Err(err).
			Str("user_id", userID).
			Int("page", page).
			Int("page_size", pageSize).
			Msg("Failed to get applications")

		c.JSON(http.StatusInternalServerError, response.InternalServerError("failed to retrieve applications", map[string]interface{}{
			"error": err.Error(),
		}))
		return
	}

	// Batch resolve rebranding info (eliminates N+1 queries)
	// Best effort: the assign drawer pre-selects the suggested company and a
	// failure here only costs the suggestions, not the list
	if c.Query("include_suggestions") == "true" {
		if err := appsService.SuggestOrganizations(c.Request.Context(), apps, userOrgRole, userOrgID); err != nil {
			logger.Warn().Err(err).Str("user_id", userID).Msg("Failed to compute organization suggestions")
		}
	}

	var orgIDsForRebranding []string
	for _, app := range apps {
		if app.OrganizationID != nil && *app.OrganizationID != "" {
			orgIDsForRebranding = append(orgIDsForRebranding, *app.OrganizationID)
		}
	}
	rebrandingService := local.NewRebrandingService()
	rebrandingResults := rebrandingService.BatchResolveRebranding(orgIDsForRebranding)
	for i := range apps {
		if apps[i].OrganizationID != nil && *apps[i].OrganizationID != "" {
			if res, ok := rebrandingResults[*apps[i].OrganizationID]; ok && res.Enabled {
				apps[i].RebrandingEnabled = true
				apps[i].RebrandingOrgID = &res.ResolvedOrgID
			}
		}
	}

	// Convert to list items for response
	applications := make([]*models.ApplicationListItem, len(apps))
	for i, app := range apps {
		applications[i] = app.ToListItem()
	}

	c.JSON(http.StatusOK, response.OK("applications retrieved successfully", gin.H{
		"applications": applications,
		"pagination":   helpers.BuildPaginationInfoWithSorting(page, pageSize, totalCount, sortBy, sortDirection),
	}))
}

// GetApplication handles GET /api/applications/:id - retrieves a single application
func GetApplication(c *gin.Context) {
	appID := c.Param("id")
	if appID == "" {
		c.JSON(http.StatusBadRequest, response.BadRequest("application id is required", nil))
		return
	}

	// Get current user context
	userID, userOrgID, userOrgRole, _ := helpers.GetUserContextExtended(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Unauthorized("user context required", nil))
		return
	}

	// Create applications service
	appsService := local.NewApplicationsService()

	// Get application with access validation
	app, err := appsService.GetApplication(appID, userOrgRole, userOrgID)
	if helpers.HandleAccessError(c, err, "application", appID) {
		return
	}

	// Best effort: the assign drawer pre-selects the suggested company
	if c.Query("include_suggestions") == "true" {
		if err := appsService.SuggestOrganizations(c.Request.Context(), []*models.Application{app}, userOrgRole, userOrgID); err != nil {
			logger.Warn().Err(err).Str("application_id", appID).Msg("Failed to compute organization suggestion")
		}
	}

	app.Certification = app.CertificationStatus()
	app.CertificationLevel = app.GetCertificationLevel()

	// Resolve rebranding info
	if app.OrganizationID != nil && *app.OrganizationID != "" {
		app.RebrandingEnabled, app.RebrandingOrgID = resolveRebranding(*app.OrganizationID)
	}

	c.JSON(http.StatusOK, response.OK("application retrieved successfully", app))
}

// UpdateApplication handles PUT /api/applications/:id - updates an application
func UpdateApplication(c *gin.Context) {
	appID := c.Param("id")
	if appID == "" {
		c.JSON(http.StatusBadRequest, response.BadRequest("application id is required", nil))
		return
	}

	// Parse request body
	var request models.UpdateApplicationRequest
	if err := c.ShouldBindBodyWith(&request, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, response.ValidationBadRequestMultiple(err))
		return
	}

	// Get current user context
	userID, userOrgID, userOrgRole, _ := helpers.GetUserContextExtended(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Unauthorized("user context required", nil))
		return
	}

	// Create applications service
	appsService := local.NewApplicationsService()

	// Update application
	err := appsService.UpdateApplication(appID, &request, userOrgRole, userOrgID)
	if helpers.HandleAccessError(c, err, "application", appID) {
		return
	}

	// Log the action
	logger.LogBusinessOperation(c, "applications", "update", "application", appID, true, nil)

	// Get updated application
	app, err := appsService.GetApplication(appID, userOrgRole, userOrgID)
	if err != nil {
		c.JSON(http.StatusOK, response.OK("application updated successfully", nil))
		return
	}

	c.JSON(http.StatusOK, response.OK("application updated successfully", app))
}

// AssignApplicationOrganization handles PATCH /api/applications/:id/assign - assigns organization
func AssignApplicationOrganization(c *gin.Context) {
	appID := c.Param("id")
	if appID == "" {
		c.JSON(http.StatusBadRequest, response.BadRequest("application id is required", nil))
		return
	}

	// Parse request body
	var request models.AssignApplicationRequest
	if err := c.ShouldBindBodyWith(&request, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, response.ValidationBadRequestMultiple(err))
		return
	}

	// Get current user context
	userID, userOrgID, userOrgRole, _ := helpers.GetUserContextExtended(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Unauthorized("user context required", nil))
		return
	}

	// Create applications service
	appsService := local.NewApplicationsService()

	// Assign organization
	err := appsService.AssignOrganization(appID, &request, userOrgRole, userOrgID)
	if helpers.HandleAccessError(c, err, "application", appID) {
		return
	}

	// Log the action
	logger.LogBusinessOperation(c, "applications", "assign", "application", appID, true, nil)

	// Get updated application
	app, err := appsService.GetApplication(appID, userOrgRole, userOrgID)
	if err != nil {
		c.JSON(http.StatusOK, response.OK("organization assigned successfully", nil))
		return
	}

	c.JSON(http.StatusOK, response.OK("organization assigned successfully", app))
}

// UnassignApplicationOrganization handles PATCH /api/applications/:id/unassign - removes organization
func UnassignApplicationOrganization(c *gin.Context) {
	appID := c.Param("id")
	if appID == "" {
		c.JSON(http.StatusBadRequest, response.BadRequest("application id is required", nil))
		return
	}

	// Get current user context
	userID, userOrgID, userOrgRole, _ := helpers.GetUserContextExtended(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Unauthorized("user context required", nil))
		return
	}

	// Create applications service
	appsService := local.NewApplicationsService()

	// Unassign organization
	err := appsService.UnassignOrganization(appID, userOrgRole, userOrgID)
	if helpers.HandleAccessError(c, err, "application", appID) {
		return
	}

	// Log the action
	logger.LogBusinessOperation(c, "applications", "unassign", "application", appID, true, nil)

	// Get updated application
	app, err := appsService.GetApplication(appID, userOrgRole, userOrgID)
	if err != nil {
		c.JSON(http.StatusOK, response.OK("organization unassigned successfully", nil))
		return
	}

	c.JSON(http.StatusOK, response.OK("organization unassigned successfully", app))
}

// DeleteApplication handles DELETE /api/applications/:id - soft deletes an application
func DeleteApplication(c *gin.Context) {
	appID := c.Param("id")
	if appID == "" {
		c.JSON(http.StatusBadRequest, response.BadRequest("application id is required", nil))
		return
	}

	// Get current user context
	userID, userOrgID, userOrgRole, _ := helpers.GetUserContextExtended(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Unauthorized("user context required", nil))
		return
	}

	// Create applications service
	appsService := local.NewApplicationsService()

	// Delete application
	err := appsService.DeleteApplication(appID, userOrgRole, userOrgID)
	if helpers.HandleAccessError(c, err, "application", appID) {
		return
	}

	// Log the action
	logger.LogBusinessOperation(c, "applications", "delete", "application", appID, true, nil)

	c.JSON(http.StatusOK, response.OK("application deleted successfully", nil))
}

// GetApplicationTotals handles GET /api/applications/totals - returns statistics
func GetApplicationTotals(c *gin.Context) {
	// Get current user context
	userID, userOrgID, userOrgRole, _ := helpers.GetUserContextExtended(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Unauthorized("user context required", nil))
		return
	}

	// Create applications service
	appsService := local.NewApplicationsService()

	// Get totals
	totals, err := appsService.GetApplicationTotals(userOrgRole, userOrgID)
	if err != nil {
		logger.Error().
			Err(err).
			Str("user_id", userID).
			Msg("Failed to get application totals")

		c.JSON(http.StatusInternalServerError, response.InternalServerError("failed to retrieve application totals", map[string]interface{}{
			"error": err.Error(),
		}))
		return
	}

	c.JSON(http.StatusOK, response.OK("application totals retrieved successfully", totals))
}

// GetApplicationTypeSummary handles GET /api/applications/summary - returns applications grouped by type
func GetApplicationTypeSummary(c *gin.Context) {
	// Get current user context
	userID, userOrgID, userOrgRole, _ := helpers.GetUserContextExtended(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, response.Unauthorized("user context required", nil))
		return
	}

	// Optional filters
	organizationID := c.Query("organization_id")
	systemID := c.Query("system_id")
	includeHierarchy := c.Query("include_hierarchy") == "true"

	// Pagination parameters (0 means no pagination)
	page := 0
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	pageSize := 0
	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	// Sorting parameters
	sortBy := c.DefaultQuery("sort_by", "count")
	sortDirection := c.DefaultQuery("sort_direction", "desc")

	// Create applications service
	appsService := local.NewApplicationsService()

	// Get type summary
	summary, err := appsService.GetApplicationTypeSummary(userOrgRole, userOrgID, organizationID, systemID, includeHierarchy, page, pageSize, sortBy, sortDirection)
	if err != nil {
		logger.Error().
			Err(err).
			Str("user_id", userID).
			Str("organization_id", organizationID).
			Msg("Failed to get application type summary")

		if strings.Contains(err.Error(), "access denied") {
			msg := "access denied to organization"
			if systemID != "" {
				msg = "access denied to system"
			}
			c.JSON(http.StatusForbidden, response.Forbidden(msg, nil))
			return
		}

		c.JSON(http.StatusInternalServerError, response.InternalServerError("failed to retrieve application type summary", map[string]interface{}{
			"error": err.Error(),
		}))
		return
	}

	// Build response with pagination if requested
	responseData := gin.H{
		"total":   summary.Total,
		"by_type": helpers.EnsureSlice(summary.ByType),
	}

	if pageSize > 0 {
		responseData["pagination"] = helpers.BuildPaginationInfoWithSorting(page, pageSize, summary.TotalTypes, sortBy, sortDirection)
	}

	c.JSON(http.StatusOK, response.OK("application type summary retrieved successfully", responseData))
}

// applicationListFilters reads the certification and user_domain filters shared
// by the applications list and its export. It writes a 400 and returns ok=false
// on an unknown value.
func applicationListFilters(c *gin.Context) (certifications, userDomains []string, ok bool) {
	certifications, ok = applicationCertifications(c)
	if !ok {
		return nil, nil, false
	}
	userDomains = c.QueryArray("user_domain")
	for _, userDomain := range userDomains {
		if !entities.ValidApplicationUserDomain(userDomain) {
			c.JSON(http.StatusBadRequest, response.BadRequest("invalid user_domain: use bound or unbound", nil))
			return nil, nil, false
		}
	}
	return certifications, userDomains, true
}

// applicationCertifications reads the repeatable certification filter; none
// given means the certified applications.
func applicationCertifications(c *gin.Context) ([]string, bool) {
	certifications := c.QueryArray("certification")
	for _, certification := range certifications {
		if !entities.ValidApplicationCertification(certification) {
			c.JSON(http.StatusBadRequest, response.BadRequest("invalid certification: use certified, uncertified or all", nil))
			return nil, false
		}
	}
	return certifications, true
}
