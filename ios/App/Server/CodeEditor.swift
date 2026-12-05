import LinagerKit
import SwiftUI
import UIKit

// The text of the file editor: a UITextView, because the highlighting colours single pieces of it. Long lines wrap, or the view is made as
// wide as the longest of them and scrolls sideways inside a second scroll view.

/// What the bar under the editor asks the text view to do.
@MainActor
final class CodeEditorProxy {
    fileprivate weak var view: UITextView?

    /// A tab at the cursor (the keyboard has none): replaces the selection.
    func insertTab() { view?.insertText("\t") }
    func hideKeyboard() { view?.resignFirstResponder() }
}

struct CodeEditor: UIViewRepresentable {
    @Binding var text: String
    let language: CodeLanguage?
    let wrap: Bool
    let proxy: CodeEditorProxy

    func makeCoordinator() -> Coordinator { Coordinator(self) }

    func makeUIView(context: Context) -> CodeBox {
        let box = CodeBox()
        box.textView.delegate = context.coordinator
        box.textView.text = text
        box.textView.typingAttributes = box.base
        box.wrap = wrap
        box.highlight(language)
        box.measure()
        proxy.view = box.textView
        return box
    }

    func updateUIView(_ box: CodeBox, context: Context) {
        context.coordinator.parent = self
        proxy.view = box.textView
        if box.textView.text != text {
            box.textView.text = text
            box.highlight(language)
            box.measure()
        }
        if box.wrap != wrap {
            box.wrap = wrap
            box.measure()
        }
    }

    @MainActor
    final class Coordinator: NSObject, UITextViewDelegate {
        var parent: CodeEditor

        init(_ parent: CodeEditor) { self.parent = parent }

        func textViewDidChange(_ textView: UITextView) {
            guard let box = textView.superview?.superview as? CodeBox else { return }
            // while an input method is composing the attributes are its own
            if textView.markedTextRange == nil { box.highlight(parent.language) }
            box.measure()
            parent.text = textView.text
            box.showCursor()
        }

        func textViewDidChangeSelection(_ textView: UITextView) {
            (textView.superview?.superview as? CodeBox)?.showCursor()
        }
    }
}

/// A text view inside a scroll view that moves sideways when the lines do not wrap.
final class CodeBox: UIView {
    let textView = UITextView()
    private let side = UIScrollView()
    var wrap = true {
        didSet { if wrap { side.contentOffset = .zero } }
    }
    /// The width the longest line needs.
    private var textWidth: CGFloat = 0
    private var height: CGFloat = 0
    private let font = UIFontMetrics(forTextStyle: .body).scaledFont(for: .ubMono(15))
    private let advance: CGFloat
    private let colors: [CodeTokenKind: UIColor] = [
        .comment: UIColor(Theme.mute), .string: UIColor(Theme.okT), .number: UIColor(Theme.warnT),
        .keyword: UIColor(Theme.accentT), .key: UIColor(Theme.critT),
    ]
    private let plain = UIColor(Theme.fg)
    let base: [NSAttributedString.Key: Any]

    /// The widest the view gets; a longer line wraps even with the wrapping off.
    private static let widest: CGFloat = 12_000
    private static let tabColumns = 4

    override init(frame: CGRect) {
        advance = ("0" as NSString).size(withAttributes: [.font: font]).width
        let paragraph = NSMutableParagraphStyle()
        paragraph.tabStops = []
        paragraph.defaultTabInterval = advance * CGFloat(Self.tabColumns)
        base = [.font: font, .foregroundColor: plain, .paragraphStyle: paragraph]
        super.init(frame: frame)
        textView.backgroundColor = .clear
        textView.tintColor = UIColor(Theme.accent)
        textView.autocorrectionType = .no
        textView.autocapitalizationType = .none
        textView.spellCheckingType = .no
        textView.smartQuotesType = .no
        textView.smartDashesType = .no
        textView.smartInsertDeleteType = .no
        textView.keyboardDismissMode = .interactive
        textView.alwaysBounceVertical = true
        textView.contentInsetAdjustmentBehavior = .never
        textView.textContainerInset = UIEdgeInsets(top: 8, left: 9, bottom: 8, right: 9)
        side.contentInsetAdjustmentBehavior = .never
        side.showsVerticalScrollIndicator = false
        side.isDirectionalLockEnabled = true
        side.addSubview(textView)
        addSubview(side)
    }

    @available(*, unavailable)
    required init?(coder: NSCoder) { fatalError() }

    override func layoutSubviews() {
        super.layoutSubviews()
        side.frame = bounds
        let width = wrap ? bounds.width : min(max(bounds.width, textWidth), Self.widest)
        textView.frame = CGRect(x: 0, y: 0, width: width, height: bounds.height)
        side.contentSize = CGSize(width: width, height: bounds.height)
        // the keyboard came up over the line being typed
        if bounds.height < height, textView.isFirstResponder { textView.scrollRangeToVisible(textView.selectedRange) }
        height = bounds.height
    }

    /// Counts the columns of the longest line; the typeface has one width for every sign, the wide ones of other scripts count twice.
    func measure() {
        if !wrap {
            var longest = 0, column = 0
            for u in textView.text.utf16 {
                switch u {
                case 10:
                    longest = max(longest, column)
                    column = 0
                case 9: column += Self.tabColumns - column % Self.tabColumns
                case 0xDC00...0xDFFF: break
                default: column += u >= 0x1100 ? 2 : 1
                }
            }
            longest = max(longest, column)
            let padding = textView.textContainerInset.left + textView.textContainerInset.right + textView.textContainer.lineFragmentPadding * 2
            textWidth = ceil(CGFloat(longest + 2) * advance + padding)
        }
        setNeedsLayout()
    }

    /// Colours the text. Only the pieces whose colour differs are touched, so typing does not lay the whole file out anew.
    func highlight(_ language: CodeLanguage?) {
        let storage = textView.textStorage
        let length = storage.length
        var runs: [(NSRange, UIColor)] = []
        var last = 0
        for token in Highlight.tokens(textView.text, language) where token.end <= length {
            if token.start > last { runs.append((NSRange(location: last, length: token.start - last), plain)) }
            runs.append((NSRange(location: token.start, length: token.end - token.start), colors[token.kind] ?? plain))
            last = token.end
        }
        if length > last { runs.append((NSRange(location: last, length: length - last), plain)) }
        storage.beginEditing()
        var whole = NSRange()
        if length > 0, storage.attribute(.paragraphStyle, at: 0, longestEffectiveRange: &whole, in: NSRange(location: 0, length: length)) == nil
            || whole.length < length {
            storage.setAttributes(base, range: NSRange(location: 0, length: length))
        }
        for (range, color) in runs {
            var effective = NSRange()
            let current = storage.attribute(.foregroundColor, at: range.location, longestEffectiveRange: &effective, in: range) as? UIColor
            if current != color || effective.length < range.length { storage.addAttribute(.foregroundColor, value: color, range: range) }
        }
        storage.endEditing()
        textView.typingAttributes = base
    }

    /// Scrolls sideways to the cursor; up and down the text view does it itself.
    func showCursor() {
        guard !wrap, textView.isFirstResponder, let selection = textView.selectedTextRange else { return }
        layoutIfNeeded()
        let cursor = textView.convert(textView.caretRect(for: selection.end), to: side)
        guard cursor.minX.isFinite else { return }
        side.scrollRectToVisible(CGRect(x: cursor.minX - 24, y: 0, width: 56, height: 1), animated: false)
    }
}
