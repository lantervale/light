import unittest

import idl


class PartialInterfaces(unittest.TestCase):
    def test_a_partial_interface_adds_to_the_one_already_read(self):
        dom = idl.table("interface Element : Node {\n  DOMString? getAttribute(DOMString name);\n};")
        typed = idl.table("partial interface Element {\n  [SameObject] StylePropertyMapReadOnly computedStyleMap();\n};")

        merged = idl.merge(dom["Element"], typed["Element"])

        self.assertEqual(merged["ops"], {"getAttribute": 1, "computedStyleMap": 0})

    def test_an_interface_read_once_is_kept_whole(self):
        dom = idl.table("interface Text : CharacterData {\n  Text splitText(unsigned long offset);\n};")

        merged = idl.merge({}, dom["Text"])

        self.assertEqual(merged, {"ops": {"splitText": 1}})


if __name__ == "__main__":
    unittest.main()
