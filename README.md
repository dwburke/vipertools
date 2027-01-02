# vipertools

A few viper tools to shortcut things I was repeating in my projects.

# How to get

```
go get github.com/user/vipertools
```

# Examples

```
import (
    "github.com/user/vipertools"
)

var configPattern string

init() {
    cobra.OnInitialize(initConfig)
    rootCmd.PersistentFlags().StringVar(&configPattern, "config-pattern", "configs/*.yml", "load list of config files")
}

func initConfig() {
    if err := vipertools.ReadPattern(configPattern); err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}
```

## Other Examples:

### Merge in an array of specific config files:
```
config_files := []string{
    "/etc/app/config.yml",
    os.Getenv("HOME") + "/.app-config.yml",
}
err := vipertools.MergeConfigs(config_list)
```

### Merge in all files in a directory:

This is helpful for situations where you would like a separate file for each section of your config, and then merge them all together at app run. 
For example, you might have a `configs` directory with the following files:

```
configs/
├── database.yml
├── logging.yml
├── server.yml
├── telemetry.yml
```

```
err := vipertools.ReadDir("/home/user/configs")
```

### Merge all config files for a pattern:
```
err := vipertools.ReadPattern("/home/user/configs/myapp/*.yml")
```

### Read one file in your current directory:
```
err := vipertools.ReadFile("config.yml")
```


# Pull Requests Welcome

You know the dril.

