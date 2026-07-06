package usecase

type usecase struct {
	userRepo    UserRepository
	postRepo    PostRepository
	commentRepo CommentRepository
}

// NewUsecase constructs the aggregated usecase struct
func NewUsecase(
	userRepo UserRepository,
	postRepo PostRepository,
	commentRepo CommentRepository,
) usecase {
	return usecase{
		userRepo:    userRepo,
		postRepo:    postRepo,
		commentRepo: commentRepo,
	}
}
