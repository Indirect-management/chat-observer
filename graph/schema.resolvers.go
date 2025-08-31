package graph

import (
	"context"
	"time"

	"chat-observer/graph/model"
	"chat-observer/models"
)

// UploadWebhooks is the resolver for the uploadWebhooks field.
func (r *mutationResolver) UploadWebhooks(ctx context.Context, input []*model.NewWebhook) (*model.BaseResponse, error) {
	var webhooks []interface{}
	for _, webhook := range input {
		webhooks = append(webhooks, &models.Webhook{
			ID:        webhook.ID,
			Text:      webhook.Text,
			CreatedAt: time.Now(),
		})
	}

	_, err := r.DB.Model(webhooks...).Insert()
	if err != nil {
		return &model.BaseResponse{Success: false}, err
	}

	return &model.BaseResponse{Success: true}, nil
}

// Webhooks is the resolver for the webhooks field.
func (r *queryResolver) Webhooks(ctx context.Context) ([]*model.Webhook, error) {
	var webhooks []*model.Webhook

	return webhooks, nil
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
