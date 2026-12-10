import QtQuick
import QtQuick.Shapes

Item {
    id: ring
    property real value: 0 // 0..1
    property color color
    property color track
    property real thickness: 7
    property bool square: false
    readonly property real r: (Math.min(width, height) - thickness) / 2

    Shape {
        anchors.fill: parent
        ShapePath {
            strokeColor: ring.track; strokeWidth: ring.thickness; fillColor: "transparent"
            PathAngleArc {
                centerX: ring.width / 2; centerY: ring.height / 2
                radiusX: ring.r; radiusY: ring.r; startAngle: 0; sweepAngle: 360
            }
        }
        ShapePath {
            strokeColor: ring.value > 0 ? ring.color : "transparent"
            strokeWidth: ring.thickness; fillColor: "transparent"; capStyle: ring.square ? ShapePath.FlatCap : ShapePath.RoundCap
            PathAngleArc {
                centerX: ring.width / 2; centerY: ring.height / 2
                radiusX: ring.r; radiusY: ring.r
                startAngle: -90; sweepAngle: 360 * Math.min(1, ring.value)
            }
        }
    }
}
