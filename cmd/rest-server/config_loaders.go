package main

func defaultConfigRegistry() configLoaderRegistry {
	return newConfigLoaderRegistry(
		loaderEntry{ext: ".json", loader: jsonConfigLoader{}},
	)
}
