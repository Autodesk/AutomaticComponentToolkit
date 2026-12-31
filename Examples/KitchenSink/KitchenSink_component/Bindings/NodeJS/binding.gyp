{
	"targets": [
		{
			"target_name": "kitchensink_nodeaddon",
			"sources": [ "kitchensink_nodeaddon.cc", "kitchensink_nodewrapper.cc", "kitchensink_dynamic.cc" ],
			"cflags": [ "-fexceptions " ],
			"cflags_cc": [ "-fexceptions " ],
			"msvs_settings": {
				"VCCLCompilerTool": { "ExceptionHandling": 1 }
			},
			"conditions": [
				["OS=='win'", {	"defines": [ "_HAS_EXCEPTIONS=1" ] }]
			]
		}
	]
}

