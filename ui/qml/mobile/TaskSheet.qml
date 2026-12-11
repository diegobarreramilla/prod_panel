import QtQuick
import ProdPanel

// The task form of the desktop editor, in a sheet sized for fingers.
Sheet {
    id: root
    required property I18n tr

    function edit(task) {
        form.load(task)
        open()
        // Typing straight away for a new task; editing shows the task first.
        if (!task) form.focusText()
    }

    TaskForm {
        id: form
        theme: root.theme; tr: root.tr
        touch: true
        width: parent.width
        onFinished: root.close()
    }
}
