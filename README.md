# email-forward-parser
[![Build and Test](https://github.com/reactive-apps-corp/email-forward-parser/actions/workflows/test.yml/badge.svg)](https://github.com/reactive-apps-corp/email-forward-parser/actions/workflows/test.yml)

Parses forwarded emails and extracts original content.

This is a Go port of [crisp-oss/email-forward-parser](https://github.com/crisp-oss/email-forward-parser).

## Fork

This is a fork of [darnfish/email-forward-parser](https://github.com/darnfish/email-forward-parser). The only change is the regex engine: the upstream `github.com/wasilibs/go-re2` dependency was replaced with the standard library `regexp`, dropping the CGO/WASM dependency.

```go
import regexp "github.com/wasilibs/go-re2"

// to:

import "regexp"
```

## Who uses it?

<table>
<tr>
<td align="center"><a href="https://pickupapp.io/"><img src="https://s3.darn.cloud/pickup/icons/256x256.png" height="64" /></a></td>
</tr>
<tr>
<td align="center">Pickup</td>
</tr>
</table>

## Installation
```
go get github.com/reactive-apps-corp/email-forward-parser
```

## Usage
```go
import efp "github.com/reactive-apps-corp/email-forward-parser"

result := efp.Read(body, subject)

log.Println(result.Forwarded) // true

log.Println(result)
// {
//   Forwarded: true,
//   Message: "Praesent suscipit egestas hendrerit.",
//   Email: {
//     Body: "Aenean quis diam urna.",
//     From: {
//       Name: "John Doe",
//       Address: "john.doe@acme.com"
//     },
//     To: [{
//       Name: "Bessie Berry",
//       Address: "bessie.berry@acme.com"
//     }],
//     CC: [{
//       Name: "Walter Sheltan",
//       Address: "walter.sheltan@acme.com"
//     }],
//     Subject: "Integer consequat non purus",
//     Date: "25 October 2021 at 11:17:21 EEST"
//   }
// }
```

## Licence
MIT
