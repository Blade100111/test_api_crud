package routers

import (
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context/param"
)

func init() {

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"],
        beego.ControllerComments{
            Method: "Post",
            Router: "/",
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: "/",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: "/:id",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"],
        beego.ControllerComments{
            Method: "Put",
            Router: "/:id",
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:LibrosController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: "/:id",
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"],
        beego.ControllerComments{
            Method: "Post",
            Router: "/",
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: "/",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: "/:id",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"],
        beego.ControllerComments{
            Method: "Put",
            Router: "/:id",
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"] = append(beego.GlobalControllerRouter["github.com/blade100111/test_api_crud/controllers:UsuariosController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: "/:id",
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

}
