import unittest
import os
os.environ["DISABLE_TRANSFORMERS_SUMMARIZER"] = "true"

from pipeline import process_document, classify_document_type

class TestPipeline(unittest.TestCase):
    def test_classify_invoice(self):
        text = "This is a billing invoice. Please pay the invoice amount due."
        self.assertEqual(classify_document_type(text), "Invoice")

    def test_classify_resume(self):
        text = "Curriculum Vitae of John Doe. Experience: 5 years in Go and Python. Skills: SQL."
        self.assertEqual(classify_document_type(text), "Resume")

    def test_extract_entities(self):
        text = """
        Hello, contact me at info@example.com or call +1-555-0199.
        The price is $1,250.00 USD and the deadline is Dec 25, 2026.
        This work was commissioned by SpaceX Corporation.
        """
        result = process_document(text)
        self.assertEqual(result["status"], "success")
        self.assertIn("info@example.com", result["entities"]["emails"])
        self.assertIn("+1-555-0199", result["entities"]["phone_numbers"])
        self.assertIn("$1,250.00 USD", result["entities"]["monetary_amounts"])
        self.assertIn("SpaceX", result["entities"]["organizations"])

if __name__ == "__main__":
    unittest.main()
