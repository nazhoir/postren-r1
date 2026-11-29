package icon

import (
	"fmt"

	"github.com/a-h/templ"
)

// Logo is the Postren glyph. It keeps the icon Props signature so it can be
// passed anywhere an icon function is expected, such as the team switcher.
var Logo = func(props ...Props) templ.Component {
	var p Props
	if len(props) > 0 {
		p = props[0]
	}
	size := p.Size
	if size == 0 {
		size = 24
	}
	return templ.Raw(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 24 24" fill="none" class="%s"%s><path fill-rule="evenodd" clip-rule="evenodd" d="M18.4345 2.64001H5.64017V6.90479H14.1697V11.1696H5.64017V15.4343H18.4345V2.64001Z"/><rect x="5.64001" y="17.1143" width="4.26477" height="4.26477"/><rect x="14.1696" y="17.1144" width="4.26477" height="4.26477"/></svg>`, size, size, templ.EscapeString("fill-primary "+p.Class), attrString(p.Attributes)))
}
