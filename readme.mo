`mo2html` is a reference implementation for a CLI tool that converts [modoc]
into HTML.

[modoc]: https://github.com/htogta/modoc

The CLI is used like so:

```sh
mo2html [-t layout.html] [-o output.html] input.mo
```

The `-t` flag lets you specify an HTML template. The Modoc generated HTML body
will be inserted wherever an `%%%` occurs within that template.

The `-o` flag lets you change the name of the output file. By default, it's the
same as the input file name, only the `.mo` is replaced with `.html`.
