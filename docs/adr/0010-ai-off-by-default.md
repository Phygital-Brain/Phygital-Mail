# AI is off by default

One of the privacy promises is "AI is off by default": opening a mail does not send its content to a model automatically. Auto summary ("Settings › Intelligence › Features › Mail summary") and instant reply are both off by default, and the user must turn them on. While they are off, the model is called only when the user clicks a button such as "Summarize" in the toolbar. Any new feature that sends mail content to a model automatically must follow this rule: off by default, with a switch in settings.

The exception is a background feature that the user turns on explicitly and that has its own switch in settings, such as auto labeling of new mail (`AutoLabel`). It runs only after the user has configured a model.
