package handlers

type Container struct {
	Project *ProjectHandler
	Service *ServiceHandler
	Review  *ReviewHandler
	Gallery *GalleryHandler
	Order   *OrderHandler
	Movie   *MovieHandler
}
