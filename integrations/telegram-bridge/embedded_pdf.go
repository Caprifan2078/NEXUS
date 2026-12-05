//go:build nexus_pdf

package main

import _ "embed"

//go:embed pdf.mjs
var embeddedPdfMain string

//go:embed pdf.worker.mjs
var embeddedPdfWorker string

//go:embed pdf-LICENSE.txt
var embeddedPdfLicense string
