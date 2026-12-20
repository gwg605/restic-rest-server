package main

func defaultConfigRegistry() configLoaderRegistry {
	yamlLoader := yamlConfigLoader{}
	return newConfigLoaderRegistry(
		loaderEntry{ext: ".json", loader: jsonConfigLoader{}},
		loaderEntry{ext: ".yaml", loader: yamlLoader},
		loaderEntry{ext: ".yml", loader: yamlLoader},
	)
}
