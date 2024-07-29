package component

func CloseResources() {
	CloseDb()
	CloseRedis()
	CloseMongo()
	NsqClose()
}
