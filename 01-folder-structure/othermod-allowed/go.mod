module example.com/othermod-allowed

go 1.26

require example.com/myapp v0.0.0

replace example.com/myapp => ../myapp
