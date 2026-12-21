# docker demo create

<!---MARKER_GEN_START-->
Create a project

### Options

| Name            | Type          | Default        | Description         |
|:----------------|:--------------|:---------------|:--------------------|
| `--debug`       | `bool`        |                | Enable debug output |
| `-l`, `--label` | `stringSlice` |                | Set project labels  |
| `--region`      | `string`      | Current region | Select a region     |
| `--replicas`    | `int`         | `1`            | Number of replicas  |


<!---MARKER_GEN_END-->

## Description

Create a project in the current region unless you specify `--region`.

## Examples

```console
$ docker demo create --replicas 3 web
```
